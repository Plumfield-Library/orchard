import { useQuery } from "@tanstack/react-query";
import { createFileRoute } from "@tanstack/react-router";
import { Spinner } from "@/components/ui/spinner";
import { BookSchema } from "@/dbtypes";
export const Route = createFileRoute("/books/$bookId")({
	component: RouteComponent,
});

function RouteComponent() {
	const { bookId } = Route.useParams();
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
				return BookSchema.parse(b);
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

	return (
		<div>
			<h1>{book.title}</h1>
			<p>{book.authors}</p>
		</div>
	);
}
