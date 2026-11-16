import { BookOpen } from "lucide-react";
import type { Book } from "@/dbtypes";
import {
	Item,
	ItemContent,
	ItemDescription,
	ItemMedia,
	ItemTitle,
} from "./ui/item";

export const BookListCard = ({ book }: { book: Book }) => (
	<Item
		variant="outline"
		render={
			<a href={`/books/${book.id}`}>
				<ItemMedia variant="image">
					<BookOpen />
				</ItemMedia>
				<ItemContent>
					<ItemTitle>{book.title}</ItemTitle>
					<ItemDescription>{book.authors}</ItemDescription>
				</ItemContent>
			</a>
		}
	></Item>
);
