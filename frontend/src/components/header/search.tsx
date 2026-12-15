import { useNavigate } from "@tanstack/react-router";
import { Filter, SearchIcon } from "lucide-react";
import { useState } from "react";
import { QueryFetchAllCollections } from "@/lib/queries";
import { useSearchState } from "@/lib/searchContext";
import { Button } from "../ui/button";
import { Field } from "../ui/field";
import {
	InputGroup,
	InputGroupAddon,
	InputGroupInput,
} from "../ui/input-group";
import { FilterDialog } from "./filter";

export function Search() {
	const { setSearch } = useSearchState();
	const navigate = useNavigate();
	function searchAndNavigate() {
		setSearch(search);
		navigate({
			to: "/search",
		});
	}
	const { data: collections } = QueryFetchAllCollections();
	const [search, setSearchQuery] = useState("");
	return (
		<Field orientation={"horizontal"} className="pl-3 w-full">
			<InputGroup>
				<InputGroupInput
					value={search}
					onChange={(e) => setSearchQuery(e.target.value)}
					className="w-full"
					onKeyDown={(e) => {
						if (e.key === "Enter") {
							e.preventDefault();
							searchAndNavigate();
						}
					}}
				/>
				<InputGroupAddon>
					<Button onClick={searchAndNavigate} variant="ghost" size="icon-sm">
						<SearchIcon />
					</Button>
				</InputGroupAddon>
			</InputGroup>
			<FilterDialog
				collections={collections?.collection_response?.list ?? []}
				Trigger={
					<Button variant="outline">
						<Filter />
					</Button>
				}
			/>
		</Field>
	);
}
