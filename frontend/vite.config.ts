/// <reference types="./src/globals.d.ts"/>
import { resolve } from "node:path";
import tailwindcss from "@tailwindcss/vite";
import { devtools } from "@tanstack/devtools-vite";
import { tanstackRouter } from "@tanstack/router-plugin/vite";
import react from "@vitejs/plugin-react";
import { defineConfig, type Plugin } from "vite";
import config from "../config.json" with { type: "json" };

const branding = (): Plugin => ({
	name: "branding",
	transformIndexHtml: (html) => ({
		html: html.replaceAll("%APP_NAME%", config.library_name),
		tags: [],
	}),
});

export default defineConfig({
	plugins: [
		devtools(),
		tanstackRouter({
			target: "react",
			autoCodeSplitting: true,
		}),
		react(),
		tailwindcss(),
		branding(),
	],
	server: {
		proxy: {
			"/auth": "http://localhost:8080",
			"/api": "http://localhost:8080",
		},
	},
	resolve: {
		alias: {
			"@": resolve(import.meta.dirname, "./src"),
		},
	},
	define: {
		__APP_NAME__: JSON.stringify(config.library_name),
	},
});
