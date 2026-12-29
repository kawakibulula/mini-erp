const idr = new Intl.NumberFormat("id-ID");
const localDate = new Intl.DateTimeFormat(undefined, {
  dateStyle: "medium",
  timeStyle: "short",
});

export function rupiah(value: number | string) {
  return `Rp ${idr.format(typeof value === "string" ? BigInt(value) : value)}`;
}

export function dateTime(date: string) {
  return localDate.format(new Date(date));
}

export function relativeTime(date: string) {
  const seconds = Math.max(
    0,
    Math.floor((Date.now() - Date.parse(date)) / 1000),
  );
  if (seconds < 60) return "Just now";
  if (seconds < 3600) return `${Math.floor(seconds / 60)}m ago`;
  if (seconds < 86400) return `${Math.floor(seconds / 3600)}h ago`;
  return `${Math.floor(seconds / 86400)}d ago`;
}
