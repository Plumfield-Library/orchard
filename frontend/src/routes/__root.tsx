import { createRootRoute, Outlet } from "@tanstack/react-router";
import { Search } from "@/components/header/search";
import { Button } from "@/components/ui/button";
import "@/index.css";
import { TanStackDevtools } from "@tanstack/react-devtools";
import { QueryClientProvider } from "@tanstack/react-query";
import { ReactQueryDevtoolsPanel } from "@tanstack/react-query-devtools";
import { BookBookmark, SidebarIcon } from "lucide-react";
import { Collections } from "@/components/sidebar/collections";
import { Footer } from "@/components/sidebar/footer";
import { PatronPages } from "@/components/sidebar/patronPages";
import { Separator } from "@/components/ui/separator";
import {
	Sidebar,
	SidebarContent,
	SidebarHeader,
	SidebarInset,
	SidebarProvider,
	SidebarTrigger,
} from "@/components/ui/sidebar";
import { Toaster, ToastProvider } from "@/components/ui/toast";
import { TooltipProvider } from "@/components/ui/tooltip";
import { FilterStateProvider } from "@/lib/filterContext";
import { queryClient } from "@/lib/queries";
import { SearchContextProvider } from "@/lib/searchContext";

export const Route = createRootRoute({
	component: RootComponent,
});

function RootComponent() {
	return (
		<SearchContextProvider>
			<FilterStateProvider>
				<QueryClientProvider client={queryClient}>
					<div className="bg-sidebar">
						<ToastProvider>
							<TooltipProvider>
								<SidebarProvider>
									<Sidebar variant="inset">
										<SidebarHeader>
											<div className="flex gap-2 items-center">
												<BookBookmark />
												<span className="text-lg">{__APP_NAME__}</span>
											</div>
										</SidebarHeader>
										<SidebarContent>
											<Collections />
											<PatronPages />
										</SidebarContent>
										<Footer />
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
							<Toaster />
						</ToastProvider>
					</div>
					<TanStackDevtools
						plugins={[
							{
								name: "TanStack Query",
								render: <ReactQueryDevtoolsPanel client={queryClient} />,
							},
						]}
					/>
				</QueryClientProvider>
			</FilterStateProvider>
		</SearchContextProvider>
	);
}
