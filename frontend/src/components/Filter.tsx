import { useFilterState } from "@/lib/filterContext";
import { Button } from "./ui/button";

export function Filter() {
	const { collection, setCollection } = useFilterState();
	if (collection) {
		return (
			<div className="flex items-center gap-4">
				<span>Filters:</span>
				<Button variant={"secondary"} onClick={() => setCollection(null)}>
					{collection}
				</Button>
			</div>
		);
	}
}
