import { z } from "zod";
import { bookSchema, collectionSchema, tagSchema } from "./database.gen";

export const BookResponseModel = z.array(bookSchema);
export const CollectionListModel = z.array(collectionSchema);

export type CollectionList = z.infer<typeof CollectionListModel>;
export type BookResponse = z.infer<typeof BookResponseModel>;

export const TagsArray = z.array(tagSchema);
