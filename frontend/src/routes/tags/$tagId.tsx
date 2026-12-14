import { useQuery } from "@tanstack/react-query";
import { createFileRoute } from "@tanstack/react-router";
import { BookListCard } from "@/components/BookListCard";
import { Filter } from "@/components/Filter";
import { Loading } from "@/components/Loading";
import { useFilterState } from "@/lib/filterContext";
import { tagSchema } from "@/types/database.gen";
import { TagBooksResultModel } from "@/types/types";

export const Route = createFileRoute("/tags/$tagId")({
	component: RouteComponent,
});
async function fetchBooks(tagId: string, collection: number | null) {
	const resp = await fetch(
		`/api/tags/${tagId}/books?collection=${collection ?? 0}`,
	);
	if (!resp.ok) {
		throw new Error("Server Error", { cause: 500 });
	}
	const body = await resp.json();
	return TagBooksResultModel.parse(body);
}
async function fetchTag(tagId: string) {
	const resp = await fetch(`/api/tags/${tagId}`);
	if (!resp.ok) {
		throw new Error("Server Error", { cause: 500 });
	}
	const body = await resp.json();
	return tagSchema.parse(body);
}
function RouteComponent() {
	const { tagId } = Route.useParams();
	const { collection } = useFilterState();
	const { data: books, isPending } = useQuery({
		queryKey: [`tag_${tagId}_books`, collection],
		queryFn: () => fetchBooks(tagId, collection),
	});
	const { data: tag, isPending: tagLoading } = useQuery({
		queryKey: [`tag_${tagId}`],
		queryFn: () => fetchTag(tagId),
	});
	if (isPending || tagLoading) {
		return <Loading />;
	}
	return (
		<div className="p-2 typeset">
			<h1>{tag?.name}</h1>
			<Filter />
			<div className="flex flex-col gap-2 pt-2">
				{books?.data && books.data.length > 0 ? (
					books?.data.map((b) => <BookListCard book={b} />)
				) : (
					<p>No books found</p>
				)}
			</div>
		</div>
	);
}
