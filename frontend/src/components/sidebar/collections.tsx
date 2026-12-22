import { useNavigate } from "@tanstack/react-router";
import { useFilterState } from "@/lib/filterContext";
import { QueryFetchAllCollections } from "@/lib/queries";
import {
	SidebarGroup,
	SidebarGroupLabel,
	SidebarMenu,
	SidebarMenuButton,
	SidebarMenuItem,
} from "../ui/sidebar";

export function Collections() {
	const navigate = useNavigate();
	const { data: collections } = QueryFetchAllCollections();
	const { setCollection, collection } = useFilterState();
	return (
		<SidebarGroup>
			<SidebarGroupLabel>Collections</SidebarGroupLabel>
			<SidebarMenu>
				<SidebarMenuItem>
					<SidebarMenuButton
						onClick={() => {
							setCollection(null);
							navigate({
								to: "/",
							});
						}}
					>
						All
					</SidebarMenuButton>
				</SidebarMenuItem>
				{collections?.collection_response?.list?.map((c) => (
					<SidebarMenuItem key={c.id}>
						<SidebarMenuButton
							isActive={collection === c.id}
							onClick={() => {
								setCollection(c.id);
								navigate({
									to: "/",
								});
							}}
						>
							{c.name}
						</SidebarMenuButton>
					</SidebarMenuItem>
				))}
			</SidebarMenu>
		</SidebarGroup>
	);
}
