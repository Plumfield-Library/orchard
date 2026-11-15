import { z } from "zod";

/*
type Patron struct {
	UserID        int    `json:"user_id"`
	FirstName     string `json:"first_name"`
	LastName      string `json:"last_name"`
	Email         string `json:"email"`
	CanCheckout   bool   `json:"can_checkout"`
	CanPlaceHolds bool   `json:"can_place_holds"`
}
*/
export const PatronModel = z.object({
	user_id: z.int(),
	first_name: z.string(),
	last_name: z.string(),
	email: z.email(),
	can_checkout: z.boolean(),
	can_place_holds: z.boolean(),
});

export const CollectionModel = z.object({
	name: z.string(),
	id: z.number(),
	lending: z.boolean(),
});
export const CollectionListModel = z.array(CollectionModel);

export type Patron = z.infer<typeof PatronModel>;
export type CollectionList = z.infer<typeof CollectionListModel>;
export type Collection = z.infer<typeof CollectionModel>;
