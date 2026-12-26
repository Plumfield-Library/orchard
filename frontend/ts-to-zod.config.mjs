/** @type {import("ts-to-zod").TsToZodConfig} */
export default [
	{
		name: "shared",
		input: "../tmp/tygo/shared.out.ts",
		output: "src/types/shared.gen.ts",
		inferredTypes: "src/types/inferred-shared.gen.ts",
	},
	{
		name: "database",
		input: "../tmp/tygo/database.out.ts",
		output: "src/types/database.gen.ts",
		inferredTypes: "src/types/inferred.gen.ts",
	},
	{
		name: "api",
		input: "../tmp/tygo/api.out.ts",
		output: "src/types/api.gen.ts",
		inferredTypes: "src/types/inferred-api.gen.ts",
	},
];
