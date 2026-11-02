import { readFileSync } from "node:fs";
import { join } from "node:path";

import {
	Client,
	isFullPage,
	type PropertyFilter,
	type QueryDataSourceResponse,
} from "@notionhq/client";
import { Plugin } from "@opencode/plugin";
import z from "zod";

const DATA_SOURCE_ID = "40bc64a1-4d4e-80bb-8090-000b6843761a";
const COLUMNS = [
	"status",
	"priority",
	"last_seen_date",
	"title",
	"location",
	"package",
	"id",
] as const;

const BugModel = z.object({
	context: z
		.string()
		.describe(
			"Any context for the bug: notes, locations, examples. Written in markdown",
		),
	priority: z
		.enum(["P0", "P1", "P2", "P3"])
		.describe("The priority of the bug. Range of P0 - P3"),
	title: z.string().describe("The title of the bug"),
	location: z
		.string()
		.describe("The file(s) or package(s) where the bug occurred"),
	packages: z
		.array(z.enum(["db", "main", "openlibrary", "dbclient"]))
		.describe("The Go packages where the bug occurred"),
});
type BugSchema = z.infer<typeof BugModel>;
/**
 * The OpenCode server does not load `.opencode/.env` into its own process, so
 * fall back to reading the token from that file.
 */
function loadToken(directory: string): string {
	const fromEnv = process.env.N_KEY;
	if (fromEnv) return fromEnv;

	try {
		const contents = readFileSync(join(directory, ".opencode", ".env"), "utf8");
		for (const line of contents.split(/\r?\n/)) {
			const match = /^\s*N_KEY\s*=(.*)$/.exec(line);
			if (match) {
				const value = match[1].trim().replace(/^(['"])(.*)\1$/, "$2");
				if (value) return value;
			}
		}
	} catch {
		// Report the missing token below instead of the read failure.
	}

	throw new Error(
		"N_KEY is not set. Add it to .opencode/.env or export it in the environment.",
	);
}

function notion(directory: string): Client {
	return new Client({ auth: loadToken(directory) });
}

/** Keep each cell on one line so the tab-separated output stays parseable. */
function cell(value: string | undefined): string {
	return (value ?? "").replace(/[\t\r\n]+/g, " ").trim();
}

function errorMessage(error: unknown): string {
	return error instanceof Error ? error.message : String(error);
}

async function listBugs(directory: string, open: boolean): Promise<string> {
	let filters: Record<"filter", PropertyFilter> | undefined;
	if (open) {
		filters = {
			filter: {
				property: "Status",
				status: {
					group_does_not_equal: "Complete", //WARN Needs the Notion-Beta header
				},
			},
		};
	} else {
		filters = {
			filter: {
				property: "Status",
				status: {
					group_equals: "Complete", //WARN Needs the Notion-Beta header
				},
			},
		};
	}
	try {
		// TODO: Paginate API
		const response = await notion(directory).request<QueryDataSourceResponse>({
			path: `data_sources/${DATA_SOURCE_ID}/query`,
			method: "post",
			headers: {
				"Notion-Beta": "status-group-filters-2026-10-06",
			},
			body: filters,
		});
		// const response = await notion(directory).dataSources.query({
		// 	data_source_id: DATA_SOURCE_ID,
		// 	...filters,
		// });

		const rows: string[] = [];
		for (const page of response.results) {
			if (!isFullPage(page)) continue;

			const properties = page.properties;
			const title = properties.Title;
			if (title?.type !== "title") continue;

			const status = properties.Status;
			const priority = properties.Priority;
			const lastSeen = properties["Last Seen"];
			const location = properties.Location;
			const packages = properties.Packages;

			rows.push(
				[
					cell(status?.type === "status" ? status.status?.name : undefined),
					cell(priority?.type === "select" ? priority.select?.name : undefined),
					cell(lastSeen?.type === "date" ? lastSeen.date?.start : undefined),
					cell(title.title.map((span) => span.plain_text).join("")),
					cell(
						location?.type === "rich_text"
							? location.rich_text.map((span) => span.plain_text).join("")
							: undefined,
					),
					cell(
						packages?.type === "multi_select"
							? packages.multi_select.map((pkg) => pkg.name).join()
							: undefined,
					),
					page.id,
				].join("\t"),
			);
		}

		return [COLUMNS.join("\t"), ...rows].join("\n");
	} catch (error) {
		throw new Error(`Unable to fetch bugs: ${errorMessage(error)}`);
	}
}

async function fetchBugMarkdown(
	directory: string,
	pageId: string,
): Promise<string> {
	try {
		const page = await notion(directory).pages.retrieveMarkdown({
			page_id: pageId,
		});
		const warnings = page.warnings
			?.map((warning) => `${warning.code}: ${warning.message}`)
			.join("; ");
		const suffix = page.truncated
			? `\n\n[truncated${warnings ? ` (${warnings})` : ""}]`
			: "";
		return page.markdown + suffix;
	} catch (error) {
		throw new Error(`Unable to fetch bug ${pageId}: ${errorMessage(error)}`);
	}
}

async function createBug(bug: BugSchema, directory: string) {
	try {
		const res = await notion(directory).pages.create({
			parent: {
				data_source_id: DATA_SOURCE_ID,
			},
			markdown: bug.context,
			properties: {
				Title: {
					type: "title",
					title: [
						{
							text: {
								content: bug.title,
							},
						},
					],
				},
				Status: {
					type: "status",
					status: {
						name: "Not started",
					},
				},
				"Last Seen": {
					type: "date",
					date: {
						start: new Date().toISOString().slice(0, 10),
					},
				},
				Priority: {
					type: "select",
					select: {
						name: bug.priority,
					},
				},
				Location: {
					type: "rich_text",
					rich_text: [
						{
							text: {
								content: bug.location,
							},
						},
					],
				},
				Packages: {
					type: "multi_select",
					multi_select: bug.packages.map((p) => ({ name: p })),
				},
			},
		});
		return `Bug ID: ${res.id}`;
	} catch (e) {
		throw new Error(`Unable to create bug ${bug.title}: ${errorMessage(e)}`);
	}
}

export default Plugin.define({
	id: "plumfield.notion-bugs",
	async setup(ctx) {
		const directory = ctx.location.project.directory;

		await ctx.tool.transform((editor) => {
			editor.add({
				name: "create_new_bug",
				description:
					"Creates a new bug in the database. Returns the bug id if OK",
				input: BugModel,
				async execute(input) {
					return { content: await createBug(input, directory) };
				},
			});
			editor.add({
				name: "list_open_bugs",
				description:
					"List all open bugs from Notion as tab-separated rows with columns: status, priority, last_seen_date, title, location, package, id.",
				input: {
					type: "object",
					properties: {},
					additionalProperties: false,
				},
				async execute() {
					return { content: await listBugs(directory, true) };
				},
			});
			editor.add({
				name: "list_past_bugs",
				description:
					"Lists all closed bugs from Notion as tab-separated rows with columns: status, priority, last_seen_date, title, location, package, id.",
				input: {
					type: "object",
					properties: {},
					additionalProperties: false,
				},
				async execute() {
					return { content: await listBugs(directory, false) };
				},
			});

			editor.add({
				name: "fetch_bug_markdown",
				description: "Fetch the page content for a Notion bug as Markdown.",
				input: {
					type: "object",
					properties: {
						page_id: {
							type: "string",
							description: "The id of the bug to fetch",
						},
					},
					required: ["page_id"],
					additionalProperties: false,
				},
				async execute(input) {
					const { page_id } = input as { page_id: string };
					return { content: await fetchBugMarkdown(directory, page_id) };
				},
			});
		});
	},
});
