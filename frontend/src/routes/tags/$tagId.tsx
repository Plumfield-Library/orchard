import { useQuery } from "@tanstack/react-query";
import { createFileRoute } from "@tanstack/react-router";
import { BookListCard } from "@/components/BookListCard";
import { Loading } from "@/components/Loading";
import { tagSchema } from "@/types/database.gen";
import { TagBooksResultModel } from "@/types/types";

export const Route = createFileRoute("/tags/$tagId")({
	component: RouteComponent,
});
async function fetchBooks(tagId: string) {
	const resp = await fetch(`/api/tags/${tagId}/books`);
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
	const { data: books, isLoading } = useQuery({
		queryKey: [`tag_${tagId}_books`],
		queryFn: () => fetchBooks(tagId),
	});
	const { data: tag, isLoading: tagLoading } = useQuery({
		queryKey: [`tag_${tagId}`],
		queryFn: () => fetchTag(tagId),
	});
	if (isLoading || tagLoading) {
		return <Loading />;
	}
	return (
		<div className="p-2 typeset">
			<h1>{tag?.name}</h1>
			<div className="flex flex-col gap-2 pt-2">
				{books?.data.map((b) => (
					<BookListCard book={b} />
				))}
			</div>
		</div>
	);
}
