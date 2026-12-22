import { createFileRoute, useNavigate } from "@tanstack/react-router";
import { BookOpen } from "lucide-react";
import { useState } from "react";
import { Loading } from "@/components/Loading";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Checkbox } from "@/components/ui/checkbox";
import { Field, FieldGroup } from "@/components/ui/field";
import {
	Item,
	ItemActions,
	ItemContent,
	ItemDescription,
	ItemMedia,
	ItemTitle,
} from "@/components/ui/item";
import { Label } from "@/components/ui/label";
import {
	QueryFetchAllCollections,
	QueryFetchMe,
	QueryHolds,
	queryClient,
} from "@/lib/queries";
import type { Request } from "@/types/inferred-api.gen";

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
	const { data: collections } = QueryFetchAllCollections();
	const { data: holds, isLoading: holdsIsLoading } = QueryHolds(
		active,
		expired,
	);
	async function release(hold: number) {
		const req: Request = {
			hold: {
				type: "release",
				hold_id: hold,
			},
		};
		await fetch("/api/public", {
			method: "POST",
			credentials: "include",
			body: JSON.stringify(req),
		}).then(() =>
			queryClient.invalidateQueries({
				queryKey: ["holds"],
				refetchType: "all",
			}),
		);
	}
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
			<div className="flex gap-2">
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
				<Button
					variant={"secondary"}
					onClick={() => queryClient.invalidateQueries({ queryKey: ["holds"] })}
				>
					Refresh
				</Button>
			</div>
			<div className="flex flex-col gap-2 pt-2">
				{hs.length > 0 ? (
					hs.map((h) => (
						<Item variant={"outline"}>
							<ItemMedia variant="image">
								<BookOpen />
							</ItemMedia>
							<ItemContent>
								<ItemTitle>
									{h.book?.title}{" "}
									<Badge>
										{
											collections?.collection_response?.list?.filter(
												(c) => c.id == h.book?.collection,
											)[0].name
										}
									</Badge>
								</ItemTitle>
								<ItemDescription>
									Expires on {parseDate(h.expires_at)[0]}
								</ItemDescription>
							</ItemContent>
							<ItemActions>
								<Button onClick={async () => release(h.id)}>Release</Button>
							</ItemActions>
						</Item>
					))
				) : (
					<p>No holds found</p>
				)}
			</div>
		</div>
	);
}
