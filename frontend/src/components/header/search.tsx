import { Filter, SearchIcon } from "lucide-react";
import { QueryFetchAllCollections } from "@/lib/queries";
import { Button } from "../ui/button";
import { Field } from "../ui/field";
import {
	InputGroup,
	InputGroupAddon,
	InputGroupInput,
} from "../ui/input-group";
import { FilterDialog } from "./filter";
export function Search() {
	const { data: collections } = QueryFetchAllCollections();
	return (
		<Field orientation={"horizontal"} className="pl-3 w-full">
			<InputGroup>
				<InputGroupInput className="w-full" />
				<InputGroupAddon>
					<Button variant="ghost" size="icon-sm">
						<SearchIcon />
					</Button>
				</InputGroupAddon>
			</InputGroup>
			<FilterDialog
				collections={collections ?? []}
				Trigger={
					<Button variant="outline">
						<Filter />
					</Button>
				}
			/>
		</Field>
	);
}
