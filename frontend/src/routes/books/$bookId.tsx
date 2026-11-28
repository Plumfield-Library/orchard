import { useQuery } from "@tanstack/react-query";
import { createFileRoute } from "@tanstack/react-router";
import { BookTag } from "@/components/BookTagButton";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Spinner } from "@/components/ui/spinner";
import { QueryFetchAllCollections, QueryFetchMe } from "@/lib/queries";
import { parseAuthors, parseTags } from "@/lib/utils";
import { fetchBookByIdRowSchema } from "../../../types/database.gen";
import type { Tag } from "../../../types/inferred.gen";
export const Route = createFileRoute("/books/$bookId")({
	component: BookPage,
});

export function BookPage() {
	const { bookId } = Route.useParams();
	const { data: collections } = QueryFetchAllCollections();
	const { data: user } = QueryFetchMe();
	const {
		data: book,
		isPending,
		error,
	} = useQuery({
		queryKey: ["book", bookId],
		queryFn: () =>
			fetch(`/api/books/${bookId}`).then(async (r) => {
				if (!r.ok) throw new Error(r.statusText);
				const b = await r.json();
				return fetchBookByIdRowSchema.parse(b);
			}),
		staleTime: 5 * 60 * 1000,
	});
	if (isPending) {
		// TODO: Refactor to use a <Skeleton/> or something
		return <Spinner />;
	}
	if (error != null) {
		// TODO: Refactor to use real error state
		return <p>{error.message}</p>;
	}
	const collection = collections?.filter((c) => c.id === book.collection)[0];
	let tags: Tag[] = [];
	try {
		tags = parseTags(book.tags);
	} catch (e) {
		console.error("Unable to parse tags");
		console.error(e);
	}

	return (
		<div className="typeset typeset-doc p-4">
			<div className="flex justify-between items-center flex-wrap">
				<div className="flex gap-4 flex-1 items-center">
					<h1 className="mt-0">{book.title}</h1>
					{collection ? <Badge>{collection.name}</Badge> : ""}
				</div>
				{user ? <Button>Place Hold</Button> : ""}
			</div>

			<div>
				{parseAuthors(book.authors ?? "").map((s) => (
					<Badge variant={"outline"}>{s}</Badge>
				))}
			</div>
			{book.description}
			{tags.length > 0 ? (
				<div>
					<h3>Tags</h3>
					{tags.map((t) => (
						<BookTag tag={t} />
					))}
				</div>
			) : (
				""
			)}
			<div className=" p-4 pt-0  rounded border ">
				<h3 className="mt-2">Review</h3>
				{book.book_review?.split("\n").map((s) => (
					<p>{s}</p>
				))}
			</div>
		</div>
	);
}
