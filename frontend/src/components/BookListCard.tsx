import { Link } from "@tanstack/react-router";
import { BookOpen } from "lucide-react";
import { QueryFetchAllCollections } from "@/lib/queries";
import type { Book } from "@/types/inferred.gen.ts";
import { Badge } from "./ui/badge";
import {
	Item,
	ItemActions,
	ItemContent,
	ItemDescription,
	ItemMedia,
	ItemTitle,
} from "./ui/item";

export const BookListCard = ({ book }: { book: Book }) => {
	const { data: collections } = QueryFetchAllCollections();
	const collection = collections?.collection_response?.list?.filter(
		(c) => c.id === book.collection,
	)[0];
	return (
		<Item
			key={book.id}
			variant="outline"
			render={
				<Link to={"/books/$bookId"} params={{ bookId: String(book.id) }}>
					<ItemMedia variant="image">
						<BookOpen />
					</ItemMedia>
					<ItemContent>
						<ItemTitle>{book.title}</ItemTitle>
						<ItemDescription>{book.authors}</ItemDescription>
					</ItemContent>
					<ItemActions>
						{collection ? (
							<Badge variant="outline">{collection.name}</Badge>
						) : (
							""
						)}
					</ItemActions>
				</Link>
			}
		></Item>
	);
};
