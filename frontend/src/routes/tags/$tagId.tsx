import { useQuery } from "@tanstack/react-query";
import { createFileRoute } from "@tanstack/react-router";
import { BookListCard } from "@/components/BookListCard";
import { Filter } from "@/components/Filter";
import { Loading } from "@/components/Loading";
import { useFilterState } from "@/lib/filterContext";
import { responseSchema } from "@/types/api.gen";
import type { Request } from "@/types/inferred-api.gen";

export const Route = createFileRoute("/tags/$tagId")({
	component: RouteComponent,
});
async function fetchBooks(tagId: string, collection: number | null) {
	const req: Request = {
		book: {
			type: "list",
			addons: {
				tags: false,
			},
			filter: {
				tags: [Number(tagId)],
				collection: collection ?? 0,
				page: 0,
			},
		},
		tag: {
			tag_id: Number(tagId),
			type: "single",
		},
	};
	const resp = await fetch("/api/public", {
		method: "POST",
		body: JSON.stringify(req),
	});
	if (!resp.ok) {
		throw new Error("Server Error", { cause: 500 });
	}
	const body = await resp.json();
	return responseSchema.parse(body);
}
function RouteComponent() {
	const { tagId } = Route.useParams();
	const { collection } = useFilterState();
	const { data, isPending } = useQuery({
		queryKey: [`tag_${tagId}_books`, collection],
		queryFn: () => fetchBooks(tagId, collection),
	});
	const books = data?.book_response?.book_list;
	if (isPending) {
		return <Loading />;
	}
	return (
		<div className="p-2 typeset">
			<h1>{data?.tag_response?.tag.name}</h1>
			<Filter />
			<div className="flex flex-col gap-2 pt-2">
				{books && books.length > 0 ? (
					books.map((b) => <BookListCard book={b} />)
				) : (
					<p>No books found</p>
				)}
			</div>
		</div>
	);
}
