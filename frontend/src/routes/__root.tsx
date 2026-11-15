import { createRootRoute, Outlet } from "@tanstack/react-router";
import { Search } from "@/components/header/search";
import { Button } from "@/components/ui/button";
import "@/index.css";
import { BookBookmark, SidebarIcon } from "lucide-react";
import { Collections } from "@/components/sidebar/collections";
import { User } from "@/components/sidebar/user";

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
import { FilterStateProvider } from "@/lib/filterContext";
import { QueryFetchAllCollections, QueryFetchMe } from "@/lib/queries";

export const Route = createRootRoute({
	component: RootComponent,
});

function RootComponent() {
	const { data: user, error, isLoading } = QueryFetchMe();
	const { data: collections, error: colError } = QueryFetchAllCollections();
	if (error) {
		// log the error; leave the page to render so user sees a login button
		console.error(error);
	}
	if (colError) {
		console.log(colError);
	}
	return (
		<div className="bg-sidebar">
			<FilterStateProvider>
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
								<SidebarContent>
									<Collections collections={collections ?? []} />
								</SidebarContent>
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
										<Search />
									</nav>

									<Outlet />
								</div>
							</SidebarInset>
						</SidebarProvider>
					</TooltipProvider>
				</ToastProvider>
			</FilterStateProvider>
		</div>
	);
}
