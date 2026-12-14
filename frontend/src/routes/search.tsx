import { createFileRoute } from "@tanstack/react-router";
import { BookListCard } from "@/components/BookListCard";
import { Spinner } from "@/components/ui/spinner";
import { useFilterState } from "@/lib/filterContext";
import { QuerySearch } from "@/lib/queries";

export const Route = createFileRoute("/search")({
	component: RouteComponent,
});

function RouteComponent() {
	const { data: books, isLoading, error } = QuerySearch();
	const { collection } = useFilterState();
	if (isLoading) {
		return <Spinner />;
	}
	if (error) {
		return error.message;
	}
	let Cards = books
		? books?.data
				.filter((b) => (collection ? b.collection == collection : true))
				.map((b) => <BookListCard book={b} />)
		: [];
	if (Cards.length < 1) {
		Cards = [<p>No books found</p>];
	}

	return (
		<div className="p-2 typeset">
			<h2>Search Results</h2>
			<div className="flex flex-col gap-2 pt-2">{Cards}</div>
		</div>
	);
}
