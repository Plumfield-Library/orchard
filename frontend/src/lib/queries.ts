import { QueryClient, useQuery } from "@tanstack/react-query";
import { responseSchema } from "@/types/api.gen";
import type { Request } from "@/types/inferred-api.gen";
import { accountSchema } from "@/types/shared.gen";
import { useFilterState } from "./filterContext";
import { useSearchState } from "./searchContext";

export const queryClient = new QueryClient({
	defaultOptions: {
		queries: {
			staleTime: 1000 * 60 * 5,
		},
	},
});
async function fetchMe() {
	const resp = await fetch("/auth/patron/me", {
		method: "GET",
		credentials: "include",
	});
	if (!resp.ok) {
		if (resp.status === 401) {
			throw new Error("Unauthorized", { cause: 401 });
		}
		throw new Error("Server Error", { cause: 500 });
	}
	const body = await resp.json();
	return accountSchema.parse(body);
}

async function fetchCollections() {
	const request: Request = {
		collection: {
			list: true,
		},
	};
	const resp = await fetch("/api/public", {
		method: "POST",
		body: JSON.stringify(request),
	});
	if (!resp.ok) {
		if (resp.status === 404) {
			throw new Error("Missing Collections", { cause: 404 });
		}
		throw new Error("Server Error", { cause: 500 });
	}
	const body = await resp.json();
	return responseSchema.parse(body);
}

async function fetchHoldsForPatron(active: boolean, expired: boolean) {
	const request: Request = {
		hold: {
			type: "fetch",
			filters: {
				active,
				expired,
			},
		},
	};
	const resp = await fetch("/api/public", {
		method: "POST",
		body: JSON.stringify(request),
		credentials: "include",
	});
	if (!resp.ok) {
		throw new Error("Server Error", { cause: 500 });
	}
	const body = await resp.json();
	return responseSchema.parse(body);
}
async function listBooksByCollection(collection: number | null) {
	const request: Request = {
		book: {
			type: "list",
			filter: {
				collection: collection ?? 0,
				tags: [],
				page: 0,
			},
			addons: {
				tags: false,
			},
		},
	};
	const resp = await fetch("/api/public", {
		method: "POST",
		body: JSON.stringify(request),
	});
	if (!resp.ok) {
		if (resp.status === 404) {
			throw new Error("Missing Collections", { cause: 404 });
		}
		throw new Error("Server Error", { cause: 500 });
	}
	const body = await resp.json();
	return responseSchema.parse(body);
}

async function searchBooks(q: string | null, p: number, c: number | null) {
	if (!q) {
		return {};
	}

	const request: Request = {
		book: {
			addons: {
				tags: false,
			},
			type: "query",
			query: q,
			filter: {
				page: p,
				tags: [],
				collection: c ?? 0,
			},
		},
	};

	const resp = await fetch("/api/public", {
		method: "POST",
		body: JSON.stringify(request),
	});
	if (!resp.ok) {
		throw new Error("Server Error", { cause: 500 });
	}
	const body = await resp.json();
	return responseSchema.parse(body);
}
export function QueryFetchMe() {
	return useQuery({
		queryKey: ["me"],
		queryFn: fetchMe,
		retry: (failureCount, error) => {
			if (error.cause === 401) return false;
			return failureCount < 3;
		},
	});
}
export function QueryFetchAllCollections() {
	return useQuery({
		queryKey: ["collections"],
		queryFn: fetchCollections,
		retry: (failureCount, error) => {
			if (error.cause === 404) return false;
			return failureCount < 3;
		},
	});
}
export function QueryFetchBooksByCollections() {
	const { collection } = useFilterState();
	return useQuery({
		queryKey: ["collections", `col_${collection}`],
		queryFn: () => listBooksByCollection(collection),
		retry: (failureCount, error) => {
			if (error.cause === 404) return false;
			return failureCount < 3;
		},
	});
}

export function QuerySearch() {
	const { search, page } = useSearchState();
	const { collection } = useFilterState();
	return useQuery({
		queryKey: ["search", `search_${search}`, `search_${page}`, collection],
		queryFn: () => searchBooks(search, page, collection),
		retry: (failureCount, error) => {
			if (error.cause === 404) return false;
			return failureCount < 3;
		},
	});
}

export function QueryHolds(active: boolean, expired: boolean) {
	return useQuery({
		queryKey: ["holds", `active_${active}`, `expired_${expired}`],
		queryFn: () => fetchHoldsForPatron(active, expired),
		retry: (failureCount, error) => {
			if (error.cause === 404) return false;
			return failureCount < 3;
		},
	});
}
