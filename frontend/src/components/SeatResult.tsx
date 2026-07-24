import { Alert } from "@/components/ui/alert";

/** Success banner shown above the seat map after a voucher is generated. The
 *  seat count comes from the response, never from a hardcoded number. */
export function SeatResult({ seats }: { seats: string[] }) {
  return (
    <Alert variant="success">
      {seats.length} seat{seats.length === 1 ? "" : "s"} assigned:{" "}
      <span className="font-semibold">{seats.join(", ")}</span>
    </Alert>
  );
}
