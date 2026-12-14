import { QueryClient, useQuery } from "@tanstack/react-query";
import { patronSchema } from "@/types/database.gen";
import {
	BookResponseModel,
	CollectionListModel,
	SearchResultsModel,
} from "@/types/types.ts";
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
	const resp = await fetch("/auth/me", {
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
	return patronSchema.parse(body);
}

async function fetchCollections() {
	const resp = await fetch("/api/collections/list", {
		method: "GET",
		credentials: "include",
	});
	if (!resp.ok) {
		if (resp.status === 404) {
			throw new Error("Missing Collections", { cause: 404 });
		}
		throw new Error("Server Error", { cause: 500 });
	}
	const body = await resp.json();
	return CollectionListModel.parse(body);
}

async function listBooksByCollection(collection: number | null) {
	const url = collection
		? `/api/books/list?collection=${collection}`
		: "/api/books/list";
	const resp = await fetch(url, {
		method: "GET",
		credentials: "include",
	});
	if (!resp.ok) {
		if (resp.status === 404) {
			throw new Error("Missing Collections", { cause: 404 });
		}
		throw new Error("Server Error", { cause: 500 });
	}
	const body = await resp.json();
	return BookResponseModel.parse(body);
}

async function searchBooks(q: string | null, p: number, c: number | null) {
	if (!q) {
		return { data: [], total: 0 };
	}
	q = encodeURIComponent(q);
	const url = `/api/books/search?q=${q}&page=${p}&collection=${c ?? 0}`;
	const resp = await fetch(url);
	if (!resp.ok) {
		throw new Error("Server Error", { cause: 500 });
	}
	const body = await resp.json();
	return SearchResultsModel.parse(body);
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
