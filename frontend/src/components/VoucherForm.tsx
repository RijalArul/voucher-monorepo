import { useState } from "react";

import { Alert } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Select } from "@/components/ui/select";
import { useAircrafts } from "@/hooks/useAircrafts";
import { useGenerateVoucher } from "@/hooks/useGenerateVoucher";
import {
  validateForm,
  type FormErrors,
  type VoucherForm as FormValues,
} from "@/lib/validation";
import { SeatResult } from "@/components/SeatResult";
import { SeatMap } from "@/components/SeatMap";

const EMPTY_FORM: FormValues = {
  name: "",
  id: "",
  flightNumber: "",
  date: "",
  aircraft: "",
};

export function VoucherForm() {
  const [form, setForm] = useState<FormValues>(EMPTY_FORM);
  const [errors, setErrors] = useState<FormErrors>({});

  const aircrafts = useAircrafts();
  const generate = useGenerateVoucher();

  const selectedAircraft = aircrafts.data?.find(
    (a) => a.code === form.aircraft,
  );
  // Empty before a voucher is generated; the seat map renders the plain grid.
  const generatedSeats = generate.isSuccess ? generate.data.seats : [];

  const setField = (key: keyof FormValues) => (value: string) => {
    setForm((prev) => ({ ...prev, [key]: value }));
    setErrors((prev) => ({ ...prev, [key]: undefined }));
    generate.reset();
  };

  const handleSubmit = (event: React.FormEvent) => {
    event.preventDefault();

    const found = validateForm(form);
    setErrors(found);
    if (Object.keys(found).length > 0) return;

    generate.mutate(form);
  };

  return (
    <Card className="w-full max-w-xl">
      <CardHeader>
        <CardTitle>Generate Seat Vouchers</CardTitle>
        <CardDescription>
          Fill in the flight details to assign promo seats.
        </CardDescription>
      </CardHeader>

      <CardContent className="flex flex-col gap-5">
        <form onSubmit={handleSubmit} className="flex flex-col gap-4" noValidate>
          <Field
            id="name"
            label="Crew Name"
            value={form.name}
            error={errors.name}
            onChange={setField("name")}
            placeholder="Sarah"
          />
          <Field
            id="id"
            label="Crew ID"
            value={form.id}
            error={errors.id}
            onChange={setField("id")}
            placeholder="98123"
          />
          <Field
            id="flightNumber"
            label="Flight Number"
            value={form.flightNumber}
            error={errors.flightNumber}
            onChange={setField("flightNumber")}
            placeholder="GA102"
          />
          <Field
            id="date"
            label="Flight Date"
            type="date"
            value={form.date}
            error={errors.date}
            onChange={setField("date")}
          />

          <div className="flex flex-col gap-1.5">
            <Label htmlFor="aircraft">Aircraft Type</Label>
            <Select
              id="aircraft"
              value={form.aircraft}
              onChange={(e) => setField("aircraft")(e.target.value)}
              disabled={aircrafts.isPending || aircrafts.isError}
              aria-invalid={Boolean(errors.aircraft)}
            >
              <option value="">
                {aircrafts.isPending ? "Loading aircraft…" : "Select aircraft"}
              </option>
              {aircrafts.data?.map((aircraft) => (
                <option key={aircraft.code} value={aircraft.code}>
                  {aircraft.name}
                </option>
              ))}
            </Select>
            <FieldError message={errors.aircraft} />
            {aircrafts.isError && (
              <p className="text-xs text-red-600">
                Could not load aircraft types. Check that the backend is
                running.
              </p>
            )}
          </div>

          <Button type="submit" size="lg" disabled={generate.isPending}>
            {generate.isPending ? "Generating…" : "Generate Vouchers"}
          </Button>
        </form>

        {generate.isError && <Alert>{generate.error.message}</Alert>}

        {generate.isSuccess && <SeatResult seats={generate.data.seats} />}

        {selectedAircraft && (
          <SeatMap
            aircraft={selectedAircraft}
            highlighted={generatedSeats}
          />
        )}
      </CardContent>
    </Card>
  );
}

interface FieldProps {
  id: keyof FormValues;
  label: string;
  value: string;
  error?: string;
  type?: string;
  placeholder?: string;
  onChange: (value: string) => void;
}

function Field({
  id,
  label,
  value,
  error,
  type = "text",
  placeholder,
  onChange,
}: FieldProps) {
  return (
    <div className="flex flex-col gap-1.5">
      <Label htmlFor={id}>{label}</Label>
      <Input
        id={id}
        type={type}
        value={value}
        placeholder={placeholder}
        aria-invalid={Boolean(error)}
        onChange={(e) => onChange(e.target.value)}
      />
      <FieldError message={error} />
    </div>
  );
}

function FieldError({ message }: { message?: string }) {
  if (!message) return null;
  return <p className="text-xs text-red-600">{message}</p>;
}
