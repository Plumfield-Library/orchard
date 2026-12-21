"use client";

import { cn } from "cn";
import { BookBookmark } from "lucide-react";
import { useState } from "react";
import { Button } from "@/components/ui/button";
import { Field, FieldGroup, FieldLabel } from "@/components/ui/field";
import { Input } from "@/components/ui/input";

export function LoginForm({
	className,
	submit,
	...props
}: React.ComponentProps<"div"> & { submit: (email: string) => void }) {
	const [email, setEmail] = useState("");
	return (
		<div className={cn("flex flex-col gap-6", className)} {...props}>
			<div>
				<FieldGroup>
					<div className="flex flex-col items-center gap-2 text-center">
						<a
							href="#"
							className="flex flex-col items-center gap-2 font-medium"
						>
							<div className="flex size-8 items-center justify-center rounded-md">
								<BookBookmark className="size-6" />
							</div>
							<span className="sr-only">{__APP_NAME__}</span>
						</a>
						<h1 className="text-xl font-bold">Login</h1>
					</div>
					<Field>
						<FieldLabel htmlFor="email">Email</FieldLabel>
						<Input
							value={email}
							onChange={(e) => setEmail(e.target.value)}
							id="email"
							type="email"
							placeholder="m@example.com"
							required
						/>
					</Field>
					<Field>
						<Button type="submit" onClick={() => submit(email)}>
							Login
						</Button>
					</Field>
				</FieldGroup>
			</div>
		</div>
	);
}
