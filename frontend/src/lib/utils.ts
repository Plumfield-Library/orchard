import type { Request } from "@/types/inferred-api.gen";
import { TagsArray } from "@/types/types";

export { cn } from "cn";

export function parseAuthors(s: string) {
	return s.split(",").map((a) => a.trim());
}
export function parseTags(s: string) {
	const json = JSON.parse(s);
	return TagsArray.parse(json);
}
export async function placeHold(book: string) {
	const req: Request = {
		hold: {
			type: "create",
			book_id: Number(book),
		},
	};
	const resp = await fetch("/api/public", {
		method: "POST",
		credentials: "include",
		body: JSON.stringify(req),
	});
	return { status: resp.ok, code: resp.status };
}
