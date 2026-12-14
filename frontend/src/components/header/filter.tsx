import type { ReactElement } from "react";
import { useFilterState } from "@/lib/filterContext";
import type { Collection } from "@/types/inferred.gen";
import type { CollectionList } from "@/types/types";
import {
	Combobox,
	ComboboxContent,
	ComboboxEmpty,
	ComboboxInput,
	ComboboxItem,
	ComboboxList,
} from "../ui/combobox";
import {
	Dialog,
	DialogContent,
	DialogHeader,
	DialogTrigger,
} from "../ui/dialog";
import { Field, FieldLabel } from "../ui/field";

export function FilterDialog({
	Trigger,
	collections,
}: {
	Trigger: ReactElement;
	collections: CollectionList;
}) {
	const { collection, setCollection } = useFilterState();
	const selected = collections.find((c) => c.id === collection) ?? null;
	return (
		<Dialog>
			<DialogTrigger render={Trigger} />
			<DialogContent>
				<DialogHeader>Filter</DialogHeader>
				<Field>
					<FieldLabel>Collection</FieldLabel>
					<Combobox
						value={selected}
						onValueChange={(c) => setCollection(c?.id ?? null)}
						items={collections}
						itemToStringLabel={(c) => c.name}
						isItemEqualToValue={(a, b) => a.id === b.id}
					>
						<ComboboxInput placeholder="Select a collection..." showClear />
						<ComboboxContent>
							<ComboboxEmpty>No collection found</ComboboxEmpty>
							<ComboboxList>
								{(item: Collection) => (
									<ComboboxItem key={item.id} value={item}>
										{item.name}
									</ComboboxItem>
								)}
							</ComboboxList>
						</ComboboxContent>
					</Combobox>
				</Field>
			</DialogContent>
		</Dialog>
	);
}
