import { createFileRoute } from "@tanstack/react-router";
import { useState } from "react";
import { Loading } from "@/components/Loading";
import { LoginForm } from "@/components/login-form";

export const Route = createFileRoute("/login")({
	component: RouteComponent,
});
async function submit(
	email: string,
	setStatus: (arg0: "loading" | "ok" | "error") => void,
) {
	setStatus("loading");
	await fetch("/auth/magic-link/request/patron", {
		method: "POST",
		body: JSON.stringify({
			email,
		}),
	}).then((r) => {
		if (r.ok) {
			setStatus("ok");
		} else {
			setStatus("error");
		}
	});
}
function RouteComponent() {
	const [status, setStatus] = useState<"loading" | "ok" | "error" | null>(null);
	if (status === null) {
		return (
			<div className="p-4 flex items-center justify-center">
				<LoginForm
					className="w-full h-full"
					submit={(e) => submit(e, setStatus)}
				/>
			</div>
		);
	}
	if (status === "loading") {
		<Loading />;
	}
	if (status === "ok") {
		return (
			<div className="p-4">
				<p className="text-center">Email sent! Check your inbox shortly.</p>
			</div>
		);
	}
	if (status === "error") {
		return (
			<div className="p-4">
				<span>error</span>
			</div>
		);
	}
}
