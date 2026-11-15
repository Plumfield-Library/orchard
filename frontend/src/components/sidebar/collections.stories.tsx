import type { Meta, StoryObj } from "@storybook/react-vite";
import { FilterStateProvider } from "@/lib/filterContext";
import { SidebarProvider } from "../ui/sidebar";
import { Collections } from "./collections";

const meta = {
	component: Collections,
} satisfies Meta<typeof Collections>;

export default meta;

type Story = StoryObj<typeof meta>;

export const Default: Story = {
	args: {
		collections: [
			{
				name: "Test",
				id: 1,
				lending: true,
			},
			{
				name: "Test 2",
				id: 2,
				lending: true,
			},
		],
	},
	decorators: [
		(Story) => (
			<FilterStateProvider>
				<SidebarProvider>
					<Story />
				</SidebarProvider>
			</FilterStateProvider>
		),
	],
};
