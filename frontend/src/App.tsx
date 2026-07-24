import { Plane } from "lucide-react";

import { VoucherForm } from "@/components/VoucherForm";

export default function App() {
  return (
    <main className="flex min-h-screen flex-col items-center bg-slate-100 px-6 py-12">
      <header className="mb-8 flex flex-col items-center gap-2 text-center">
        <div className="flex items-center gap-2 text-sky-600">
          <Plane className="h-6 w-6" aria-hidden />
          <span className="text-lg font-semibold tracking-tight">
            SkyPromo Vouchers
          </span>
        </div>
        <p className="max-w-md text-sm text-slate-500">
          Assign promo seats to crew for a flight. Each voucher gets randomly
          selected seats, one per flight and date.
        </p>
      </header>

      <VoucherForm />
    </main>
  );
}
