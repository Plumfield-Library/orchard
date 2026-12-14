import {
	createContext,
	type ReactNode,
	useContext,
	useMemo,
	useState,
} from "react";

type SearchState = {
	search: string | null;
	setSearch: (s: string | null) => void;
	page: number;
	setPage: (p: number) => void;
};

const SearchContext = createContext<SearchState | null>(null);

export function SearchContextProvider({ children }: { children: ReactNode }) {
	const [search, setSearch] = useState<string | null>(null);
	const [page, setPage] = useState(0);

	const value = useMemo(
		() => ({ search, setSearch, page, setPage }),
		[search, page],
	);

	return (
		<SearchContext.Provider value={value}>{children}</SearchContext.Provider>
	);
}

export function useSearchState() {
	const ctx = useContext(SearchContext);
	if (!ctx)
		throw new Error("useAppState must be used inside <SearchContextProvider>");
	return ctx;
}
