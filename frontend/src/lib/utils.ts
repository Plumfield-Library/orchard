import { TagsArray } from "../../types/types";

export { cn } from "cn";

export function parseAuthors(s: string) {
	return s.split(",").map((a) => a.trim());
}
export function parseTags(s: string) {
	const json = JSON.parse(s);
	return TagsArray.parse(json);
}
