import { Link } from "@tanstack/react-router";
import type { Tag } from "@/types/inferred.gen";
import { Button } from "./ui/button";

export const BookTag = ({ tag }: { tag: Tag | undefined }) => (
	<Button
		nativeButton={false}
		variant="ghost"
		render={
			<Link to="/tags/$tagId" params={{ tagId: String(tag?.id ?? "0") }} />
		}
	>
		{tag?.name}
	</Button>
);
