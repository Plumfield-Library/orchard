import { z } from "zod";
import { bookSchema, collectionSchema, tagSchema } from "./database.gen";

export const BookResponseModel = z.array(bookSchema);
export const CollectionListModel = z.array(collectionSchema);

export const SearchResultsModel = z.object({
	data: z.array(bookSchema),
	total: z.number(),
});

export const TagBooksResultModel = z.object({
	data: z.array(bookSchema),
	total: z.number(),
});
export type CollectionList = z.infer<typeof CollectionListModel>;
export type BookResponse = z.infer<typeof BookResponseModel>;

export const TagsArray = z.array(tagSchema);
