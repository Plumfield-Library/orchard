import { Card, CardContent, CardHeader, CardTitle } from "./ui/card";

export const BookListCard = ({
	title,
	description = "Set me!",
}: {
	title: string;
	description?: string;
}) => (
	<Card className="shadow hover:bg-muted">
		<CardHeader>
			<CardTitle>{title}</CardTitle>
		</CardHeader>
		<CardContent>{description}</CardContent>
	</Card>
);
