import { useNavigate } from "@tanstack/react-router";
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
	const navigate = useNavigate();
	return (
		<SidebarFooter>
			<SidebarMenu>
				{isPending ? (
					<SidebarMenuSkeleton />
				) : (
					<SidebarMenuItem>
						{!user || error ? (
							<SidebarMenuButton
								onClick={() =>
									navigate({
										to: "/login",
									})
								}
							>
								Login
							</SidebarMenuButton>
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
