import { createRootRoute, Outlet } from "@tanstack/react-router";

import "@/index.css";
import { SidebarIcon } from "lucide-react";
import { Button } from "@/components/ui/button";
import {
	Sidebar,
	SidebarContent,
	SidebarFooter,
	SidebarHeader,
	SidebarInset,
	SidebarMenu,
	SidebarMenuButton,
	SidebarMenuItem,
	SidebarProvider,
	SidebarTrigger,
} from "@/components/ui/sidebar";
import { TooltipProvider } from "@/components/ui/tooltip";

export const Route = createRootRoute({
	component: RootComponent,
});

function RootComponent() {
	return (
		<TooltipProvider>
			<SidebarProvider>
				<Sidebar>
					<SidebarHeader>
						<SidebarMenuItem>Plumfield Library</SidebarMenuItem>
					</SidebarHeader>
					<SidebarContent></SidebarContent>
					<SidebarFooter>
						<SidebarMenu>
							<SidebarMenuItem>
								<SidebarMenuButton>Login</SidebarMenuButton>{" "}
								{/* FIXME Add real login/user button */}
							</SidebarMenuItem>
						</SidebarMenu>
					</SidebarFooter>
				</Sidebar>
				<SidebarInset>
					<nav className="border-b">
						<SidebarTrigger
							render={
								<Button variant={"ghost"} size={"icon-lg"}>
									<SidebarIcon />
								</Button>
							}
						/>
					</nav>
					<Outlet />
				</SidebarInset>
			</SidebarProvider>
		</TooltipProvider>
	);
}
