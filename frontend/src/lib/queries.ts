import { QueryClient, useQuery } from "@tanstack/react-query";
import { PatronModel } from "@/types";

export const queryClient = new QueryClient();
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
	return PatronModel.parse(body);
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
