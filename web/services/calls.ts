import { apiFetch } from "@/lib/api-client";
import type { CallResultado, NextContactResponse } from "@/types/call";

export function getNextContact() {
  return apiFetch<NextContactResponse>("/calls/next", { method: "POST" });
}

export function finishCall(
  callId: string,
  resultado: CallResultado,
  observaciones: string,
  duracionSeg: number,
) {
  return apiFetch<{ message: string }>(`/calls/${callId}/finish`, {
    method: "POST",
    body: {
      resultado,
      observaciones,
      duracion_seg: duracionSeg,
    },
  });
}
