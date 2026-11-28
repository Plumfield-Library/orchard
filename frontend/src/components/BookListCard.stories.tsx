import type { Meta, StoryObj } from "@storybook/react-vite";
import { QueryClientProvider } from "@tanstack/react-query";
import { queryClient } from "@/lib/queries";
import { BookListCard } from "./BookListCard";

const meta = {
	component: BookListCard,
} satisfies Meta<typeof BookListCard>;

export default meta;

type Story = StoryObj<typeof meta>;

export const Default: Story = {
	args: {
		book: {
			id: 1,
			title: "Little Women",
			authors: "Louisa May Alcott",
			description: "Four sisters come of age in Civil War-era New England.",
			book_review:
				"A warm, character-driven classic; a cornerstone of the Plumfield shelves.",
			created_at: "2026-11-15 22:42:36",
			collection: 1,
		},
	},
	decorators: (Story) => (
		<QueryClientProvider client={queryClient}>
			<Story />
		</QueryClientProvider>
	),
};
