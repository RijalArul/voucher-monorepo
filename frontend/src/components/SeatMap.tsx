import { Fragment } from "react";

import { cn } from "@/lib/utils";
import type { Aircraft } from "@/types/api";

interface SeatMapProps {
  aircraft: Aircraft;
  /** Seats to highlight, e.g. ["3C", "7A"]. Empty before a voucher is
   *  generated — the same grid renders either way. */
  highlighted: string[];
}

/** Renders the cabin as a rows x seat-letters grid straight from the aircraft
 *  layout. Column count is derived from seatLetters, so ATR (ACDF) draws four
 *  columns and Airbus/Boeing (ABCDEF) draw six — nothing is hardcoded. The
 *  letters are split down the middle with an aisle gap, like a real cabin. */
export function SeatMap({ aircraft, highlighted }: SeatMapProps) {
  const letters = aircraft.seatLetters.split("");
  const aisleAt = Math.ceil(letters.length / 2);
  const rows = Array.from(
    { length: aircraft.rowEnd - aircraft.rowStart + 1 },
    (_, i) => aircraft.rowStart + i,
  );
  const selected = new Set(highlighted);

  return (
    <div className="overflow-x-auto rounded-lg border border-slate-200 bg-slate-50 p-4">
      <div className="mx-auto flex w-fit flex-col gap-2">
        <div className="flex gap-2 pl-8">
          {letters.map((letter, i) => (
            <Fragment key={letter}>
              {i === aisleAt && <span className="w-6" aria-hidden />}
              <span className="w-9 text-center text-xs font-medium text-slate-400">
                {letter}
              </span>
            </Fragment>
          ))}
        </div>

        <div className="flex items-center gap-4 pl-8 pt-1 text-xs text-slate-500">
          <span className="flex items-center gap-1.5">
            <span className="h-4 w-4 rounded border border-slate-200 bg-white" />
            Available
          </span>
          <span className="flex items-center gap-1.5">
            <span className="h-4 w-4 rounded border border-sky-600 bg-sky-600" />
            Assigned
          </span>
        </div>

        {rows.map((row) => (
          <div key={row} className="flex items-center gap-2">
            <span className="w-6 text-right text-xs font-medium text-slate-400">
              {row}
            </span>
            {letters.map((letter, i) => {
              const seat = `${row}${letter}`;
              const isOn = selected.has(seat);
              return (
                <Fragment key={seat}>
                  {i === aisleAt && <span className="w-6" aria-hidden />}
                  <span
                    aria-label={seat}
                    aria-selected={isOn}
                    className={cn(
                      "flex h-9 w-9 items-center justify-center rounded-md border text-xs font-medium transition-colors",
                      isOn
                        ? "border-sky-600 bg-sky-600 text-white shadow"
                        : "border-slate-200 bg-white text-slate-300",
                    )}
                  >
                    {isOn ? seat : letter}
                  </span>
                </Fragment>
              );
            })}
          </div>
        ))}
      </div>
    </div>
  );
}
