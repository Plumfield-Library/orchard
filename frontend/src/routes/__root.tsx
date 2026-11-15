import { createRootRoute, Outlet } from "@tanstack/react-router";
import { Button } from "@/components/ui/button";
import { Field } from "@/components/ui/field";
import { Input } from "@/components/ui/input";

import "@/index.css";
import { BookBookmark, SidebarIcon } from "lucide-react";
import { Separator } from "@/components/ui/separator";
import {
	Sidebar,
	SidebarContent,
	SidebarFooter,
	SidebarHeader,
	SidebarInset,
	SidebarMenu,
	SidebarMenuButton,
	SidebarMenuItem,
	SidebarMenuSkeleton,
	SidebarProvider,
	SidebarTrigger,
} from "@/components/ui/sidebar";
import { ToastProvider } from "@/components/ui/toast";
import { TooltipProvider } from "@/components/ui/tooltip";
import { User } from "@/components/user";
import { QueryFetchMe } from "@/lib/queries";

export const Route = createRootRoute({
	component: RootComponent,
});

function RootComponent() {
	const { data: user, error, isLoading } = QueryFetchMe();
	if (error) {
		// log the error; leave the page to render so user sees a login button
		console.error(error);
	}
	return (
		<div className="bg-sidebar">
			<ToastProvider>
				<TooltipProvider>
					<SidebarProvider>
						<Sidebar variant="inset">
							<SidebarHeader>
								<div className="flex gap-2 items-center">
									<BookBookmark />
									<span className="text-lg">Plumfield Library</span>
								</div>
							</SidebarHeader>
							<SidebarContent></SidebarContent>
							<SidebarFooter>
								<SidebarMenu>
									{isLoading ? (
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
						</Sidebar>
						<SidebarInset className="bg-sidebar">
							<div className="bg-white rounded flex-1">
								<nav className="border-b  flex p-3">
									<SidebarTrigger
										render={
											<Button variant={"ghost"} size={"lg"}>
												<SidebarIcon />
											</Button>
										}
									/>
									<Separator orientation="vertical" />
									<Field orientation={"horizontal"} className="pl-3">
										<Input /> <Button>Search</Button>
									</Field>
								</nav>

								<Outlet />
							</div>
						</SidebarInset>
					</SidebarProvider>
				</TooltipProvider>
			</ToastProvider>
		</div>
	);
}
