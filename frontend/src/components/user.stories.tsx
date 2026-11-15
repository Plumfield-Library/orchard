import type { Meta, StoryObj } from "@storybook/react-vite"

import { User } from "./user"
import "../index.css"

const meta = {
  component: User,
} satisfies Meta<typeof User>

export default meta

type Story = StoryObj<typeof meta>

export const Default: Story = {
  args: {
    name: "Michael Masarik",
    email: "masarikfamilymichael@gmail.com",
  },
}
