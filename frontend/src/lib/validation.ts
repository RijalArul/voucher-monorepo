import type { GenerateRequest } from "@/types/api";

export type VoucherForm = GenerateRequest;

export type FormErrors = Partial<Record<keyof VoucherForm, string>>;

const LABELS: Record<keyof VoucherForm, string> = {
  name: "Crew name",
  id: "Crew ID",
  flightNumber: "Flight number",
  date: "Flight date",
  aircraft: "Aircraft type",
};

/** Mirrors the backend rules: every field is required and the date must be a
 *  real calendar date in YYYY-MM-DD. Kept regex-free on purpose. */
export function validateForm(form: VoucherForm): FormErrors {
  const errors: FormErrors = {};

  for (const key of Object.keys(LABELS) as (keyof VoucherForm)[]) {
    if (!form[key].trim()) {
      errors[key] = `${LABELS[key]} is required.`;
    }
  }

  if (!errors.date && !isCalendarDate(form.date)) {
    errors.date = "Flight date must be a valid date.";
  }

  return errors;
}

function isCalendarDate(value: string): boolean {
  const parsed = new Date(`${value}T00:00:00Z`);
  if (Number.isNaN(parsed.getTime())) return false;
  // Round-trip guards against rollover (e.g. 2025-02-30 parsing as March 2).
  return parsed.toISOString().slice(0, 10) === value;
}
