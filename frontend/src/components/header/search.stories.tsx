import type { Meta, StoryObj } from "@storybook/react-vite";
import { QueryClientProvider } from "@tanstack/react-query";
import { FilterStateProvider } from "@/lib/filterContext";
import { queryClient } from "@/lib/queries";
import { Search } from "./search";

const meta = {
	component: Search,
} satisfies Meta<typeof Search>;

export default meta;

type Story = StoryObj<typeof meta>;

export const Default: Story = {
	decorators: [
		(Story) => (
			<QueryClientProvider client={queryClient}>
				<FilterStateProvider>
					<Story />
				</FilterStateProvider>
			</QueryClientProvider>
		),
	],
};
