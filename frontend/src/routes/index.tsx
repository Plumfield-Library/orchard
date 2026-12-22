import { createFileRoute } from "@tanstack/react-router";
import { BookListCard } from "@/components/BookListCard";
import { Loading } from "@/components/Loading";
import { QueryFetchBooksByCollections } from "@/lib/queries";

export const Route = createFileRoute("/")({
	component: Index,
});

function Index() {
	const { data: books, isPending } = QueryFetchBooksByCollections();
	if (isPending) {
		return <Loading />;
	}
	return (
		<div className="p-2">
			<div className="flex flex-col gap-2 pt-2">
				{books ? (
					books.book_response?.book_list?.map((b) => (
						<BookListCard key={b.id} book={b} />
					))
				) : (
					<p>No books found</p>
				)}
			</div>
		</div>
	);
}
