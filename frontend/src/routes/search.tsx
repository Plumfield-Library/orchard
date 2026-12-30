import { createFileRoute } from "@tanstack/react-router";
import { BookListCard } from "@/components/BookListCard";
import { Loading } from "@/components/Loading";
import { QuerySearch } from "@/lib/queries";

export const Route = createFileRoute("/search")({
	component: RouteComponent,
});

function RouteComponent() {
	const { data, isPending, error } = QuerySearch();
	if (isPending) {
		return <Loading />;
	}
	if (error) {
		return error.message;
	}
	const books = data.book_response?.book_list;
	let Cards = books?.map((b) => <BookListCard key={b.id} book={b} />) ?? [];
	if (Cards.length < 1) {
		Cards = [<p key={1}>No books found</p>];
	}

	return (
		<div className="p-2 typeset">
			<h2>Search Results</h2>
			<div className="flex flex-col gap-2 pt-2">{Cards}</div>
		</div>
	);
}
