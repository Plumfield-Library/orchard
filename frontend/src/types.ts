import { z } from "zod";
import { BookSchema, CollectionSchema } from "./dbtypes";

export const BookResponseModel = z.array(BookSchema);
export const CollectionListModel = z.array(CollectionSchema);

export type CollectionList = z.infer<typeof CollectionListModel>;
export type BookResponse = z.infer<typeof BookResponseModel>;
