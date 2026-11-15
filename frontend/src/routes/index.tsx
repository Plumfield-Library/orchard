import { createFileRoute } from "@tanstack/react-router";
import { BookListCard } from "@/components/BookListCard";

export const Route = createFileRoute("/")({
	component: Index,
});

function Index() {
	return (
		<div className="p-2">
			<div className="flex flex-col gap-2 pt-2">
				{["a", "b", "c", "d", "e"].map((n) => (
					<BookListCard title={n} />
				))}
			</div>
		</div>
	);
}
