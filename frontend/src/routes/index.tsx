import { createFileRoute } from "@tanstack/react-router";
import { BookListCard } from "@/components/BookListCard";
import { Button } from "@/components/ui/button";
import { Field } from "@/components/ui/field";
import { Input } from "@/components/ui/input";

export const Route = createFileRoute("/")({
	component: Index,
});

function Index() {
	return (
		<div className="p-2">
			<Field orientation={"horizontal"}>
				<Input /> <Button>Search</Button>
			</Field>
			<div className="flex flex-col gap-2 pt-2">
				{["a", "b", "c", "d", "e"].map((n) => (
					<BookListCard title={n} />
				))}
			</div>
		</div>
	);
}
