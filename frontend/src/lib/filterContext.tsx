// AppState.tsx
import {
	createContext,
	type ReactNode,
	useContext,
	useMemo,
	useState,
} from "react";

type FilterState = {
	collection: number | null;
	setCollection: (c: number | null) => void;
};

const FilterStateContext = createContext<FilterState | null>(null);

export function FilterStateProvider({ children }: { children: ReactNode }) {
	const [collection, setCollection] = useState<number | null>(null);

	const value = useMemo(() => ({ collection, setCollection }), [collection]);

	return (
		<FilterStateContext.Provider value={value}>
			{children}
		</FilterStateContext.Provider>
	);
}

export function useFilterState() {
	const ctx = useContext(FilterStateContext);
	if (!ctx)
		throw new Error("useFilterState must be used inside <FilterStateProvider>");
	return ctx;
}
