import { createFileRoute, useNavigate } from "@tanstack/react-router";
import { BookOpen } from "lucide-react";
import { useState } from "react";
import { Loading } from "@/components/Loading";
import { Checkbox } from "@/components/ui/checkbox";
import { Field, FieldGroup } from "@/components/ui/field";
import {
	Item,
	ItemContent,
	ItemDescription,
	ItemMedia,
	ItemTitle,
} from "@/components/ui/item";
import { Label } from "@/components/ui/label";
import { QueryFetchMe, QueryHolds } from "@/lib/queries";

export const Route = createFileRoute("/holds")({
	component: RouteComponent,
});
function parseDate(d: string): [string, Date] {
	const date = new Date(d);
	return [
		new Intl.DateTimeFormat("en-US", {
			dateStyle: "long",
		}).format(date),
		date,
	];
}
function RouteComponent() {
	const [active, setActive] = useState(true);
	const [expired, setExpired] = useState(false);
	const { data: user, isLoading } = QueryFetchMe();
	const { data: holds, isLoading: holdsIsLoading } = QueryHolds(
		active,
		expired,
	);
	const navigate = useNavigate();
	if (!user && !isLoading) {
		navigate({
			to: "/login",
		});
		return;
	}
	if (holdsIsLoading) {
		return <Loading />;
	}
	const hs = holds?.hold_response?.holds ?? [];
	return (
		<div className="p-4">
			<FieldGroup>
				<Field orientation={"horizontal"}>
					<Checkbox checked={active} onCheckedChange={setActive} />
					<Label>Active Holds</Label>
				</Field>
				<Field orientation={"horizontal"}>
					<Checkbox checked={expired} onCheckedChange={setExpired} />
					<Label>Expired Holds</Label>
				</Field>
			</FieldGroup>

			<div className="flex flex-col gap-2 pt-2">
				{hs.length > 0 ? (
					hs.map((h) => (
						<Item variant={"outline"}>
							<ItemMedia variant="image">
								<BookOpen />
							</ItemMedia>
							<ItemContent>
								<ItemTitle>{h.book?.title}</ItemTitle>
								<ItemDescription>
									Expires on {parseDate(h.expires_at)[0]}
								</ItemDescription>
							</ItemContent>
						</Item>
					))
				) : (
					<p>No holds found</p>
				)}
			</div>
		</div>
	);
}
