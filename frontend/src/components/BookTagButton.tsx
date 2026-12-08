import type { Tag } from "@/types/inferred.gen";
import { Button } from "./ui/button";

export const BookTag = ({ tag }: { tag: Tag | undefined }) => (
	<Button variant="ghost" render={<a href={`/tags/${tag?.id}`} />}>
		{tag?.name}
	</Button>
);
