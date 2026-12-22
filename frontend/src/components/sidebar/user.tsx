import { LogOutIcon, User2Icon } from "lucide-react";
import { queryClient } from "@/lib/queries";
import { Avatar, AvatarFallback } from "../ui/avatar";
import {
	DropdownMenu,
	DropdownMenuContent,
	DropdownMenuItem,
	DropdownMenuTrigger,
} from "../ui/dropdown-menu";

async function logout() {
	await fetch("/auth/logout", { method: "POST", credentials: "include" });
	queryClient.invalidateQueries({ queryKey: ["me"] });
}

export function User({ name, email }: { name: string; email: string }) {
	return (
		<DropdownMenu>
			<DropdownMenuTrigger
				nativeButton={false}
				render={
					<div className="transition-colors flex p-2 rounded-lg gap-2 items-center hover:bg-sidebar-accent hover:text-sidebar-accent-foreground">
						<Avatar>
							<AvatarFallback className="bg-primary text-white ">
								<User2Icon />
							</AvatarFallback>
						</Avatar>
						<div className="flex flex-col min-w-0 text-sm">
							<span title={name} className="truncate">
								{name}
							</span>
							<span title={email} className="truncate">
								{email}
							</span>
						</div>
					</div>
				}
			/>
			<DropdownMenuContent>
				<DropdownMenuItem className="text-destructive" onClick={logout}>
					<LogOutIcon />
					Logout
				</DropdownMenuItem>
			</DropdownMenuContent>
		</DropdownMenu>
	);
}
