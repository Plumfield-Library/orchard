import { useQuery } from "@tanstack/react-query";
import { createFileRoute } from "@tanstack/react-router";
import { BookTag } from "@/components/BookTagButton";
import { Loading } from "@/components/Loading";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { toast } from "@/components/ui/toast";
import { QueryFetchAllCollections, QueryFetchMe } from "@/lib/queries";
import { parseAuthors, placeHold } from "@/lib/utils";
import { responseSchema } from "@/types/api.gen";
import type { Request } from "@/types/inferred-api.gen";
export const Route = createFileRoute("/books/$bookId")({
	component: BookPage,
});

function BookPage() {
	const { bookId } = Route.useParams();
	const { data: collections } = QueryFetchAllCollections();
	const { data: user } = QueryFetchMe();
	const req: Request = {
		book: {
			type: "single",
			book_id: Number(bookId),
			addons: {
				tags: true,
			},
		},
	};
	const {
		data: book,
		isPending,
		error,
	} = useQuery({
		queryKey: ["book", bookId],
		queryFn: () =>
			fetch(`/api/public`, {
				method: "POST",
				body: JSON.stringify(req),
			}).then(async (r) => {
				if (!r.ok) throw new Error(r.statusText);
				const b = await r.json();
				return responseSchema.parse(b);
			}),
		staleTime: 5 * 60 * 1000,
	});

	async function PlaceHold() {
		const { status, code } = await placeHold(bookId);
		if (status) {
			toast.add({
				title: "Success!",
			});
		} else {
			if (code === 409) {
				toast.add({
					type: "error",
					title: "You already have this book on hold!",
				});
			} else {
				toast.add({
					type: "error",
					title: "Unable to place hold on book",
				});
			}
		}
	}
	if (isPending) {
		return <Loading />;
	}
	if (error != null) {
		// TODO: Refactor to use real error state
		return <p>{error.message}</p>;
	}
	const collection = collections?.collection_response?.list?.filter(
		(c) => c.id === book.book_response?.book?.collection,
	)[0];
	const tags = book.book_response?.book?.bun_tags ?? [];

	return (
		<div className="typeset typeset-doc p-4">
			<div className="flex justify-between items-center flex-wrap">
				<div className="flex gap-4 flex-1 items-center">
					<h1 className="mt-0">{book.book_response?.book?.title}</h1>
					{collection ? <Badge>{collection.name}</Badge> : ""}
				</div>
				{user ? <Button onClick={PlaceHold}>Place Hold</Button> : ""}
			</div>

			<div>
				{parseAuthors(book.book_response?.book?.authors ?? "").map((s) => (
					<Badge key={s} variant={"outline"}>
						{s}
					</Badge>
				))}
			</div>
			{book.book_response?.book?.description}
			{tags.length > 0 ? (
				<div>
					<h3>Tags</h3>
					{tags.map((t) => (
						<BookTag key={t?.id} tag={t} />
					))}
				</div>
			) : (
				""
			)}
			<div className=" p-4 pt-0  rounded border ">
				<h3 className="mt-2">Review</h3>
				<p className="whitespace-pre-line">
					{book.book_response?.book?.book_review}
				</p>
			</div>
		</div>
	);
}
