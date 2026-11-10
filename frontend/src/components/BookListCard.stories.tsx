import type { Meta, StoryObj } from "@storybook/react-vite"

import { BookListCard } from "./BookListCard"

const meta = {
  component: BookListCard,
} satisfies Meta<typeof BookListCard>

export default meta

type Story = StoryObj<typeof meta>

export const Default: Story = {
  args: {
    title: "Test123",
    description: "A new-ish test",
  },
}
