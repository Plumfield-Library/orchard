import { useFilterState } from "@/lib/filterContext";
import type { CollectionList } from "@/types";
import {
	SidebarGroup,
	SidebarGroupLabel,
	SidebarMenu,
	SidebarMenuButton,
	SidebarMenuItem,
} from "../ui/sidebar";

export function Collections({ collections }: { collections: CollectionList }) {
	const { setCollection, collection } = useFilterState();
	return (
		<SidebarGroup>
			<SidebarGroupLabel>Collections</SidebarGroupLabel>
			<SidebarMenu>
				<SidebarMenuItem>
					<SidebarMenuButton onClick={() => setCollection(null)}>
						All
					</SidebarMenuButton>
				</SidebarMenuItem>
				{collections.map((c) => (
					<SidebarMenuItem key={c.id}>
						<SidebarMenuButton
							isActive={collection === c.id}
							onClick={() => setCollection(c.id)}
						>
							{c.name}
						</SidebarMenuButton>
					</SidebarMenuItem>
				))}
			</SidebarMenu>
		</SidebarGroup>
	);
}
