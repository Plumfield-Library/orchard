import { createFileRoute } from "@tanstack/react-router";
import { BookListCard } from "@/components/BookListCard";
import { QueryFetchBooksByCollections } from "@/lib/queries";

export const Route = createFileRoute("/")({
	component: Index,
});

function Index() {
	const { data: books } = QueryFetchBooksByCollections();
	return (
		<div className="p-2">
			<div className="flex flex-col gap-2 pt-2">
				{books
					? books.map((b) => (
							<BookListCard
								title={b.title}
								href="#"
								description={b.authors ?? ""}
							/>
						))
					: ""}
			</div>
		</div>
	);
}
