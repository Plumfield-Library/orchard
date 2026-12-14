import { User } from "@/components/sidebar/user";
import {
	SidebarFooter,
	SidebarMenu,
	SidebarMenuButton,
	SidebarMenuItem,
	SidebarMenuSkeleton,
} from "@/components/ui/sidebar";
import { QueryFetchMe } from "@/lib/queries";
export const Footer = () => {
	const { data: user, error, isPending } = QueryFetchMe();
	return (
		<SidebarFooter>
			<SidebarMenu>
				{isPending ? (
					<SidebarMenuSkeleton />
				) : (
					<SidebarMenuItem>
						{!user || error ? (
							<SidebarMenuButton>Login</SidebarMenuButton>
						) : (
							<User
								email={user.email}
								name={user.first_name + " " + user.last_name}
							/>
						)}
						{/* FIXME Add real login/user button */}
					</SidebarMenuItem>
				)}
			</SidebarMenu>
		</SidebarFooter>
	);
};
