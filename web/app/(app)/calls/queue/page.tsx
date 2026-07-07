"use client";

import { motion } from "framer-motion";
import { PhoneCall } from "lucide-react";
import { useEffect, useState } from "react";

import { Button } from "@/components/ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { Textarea } from "@/components/ui/textarea";
import { useCallQueue } from "@/hooks/use-call-queue";
import type { CallResultado } from "@/types/call";

const resultados: { value: CallResultado; label: string; key: string }[] = [
  { value: "exitosa", label: "Exitosa", key: "1" },
  { value: "no_contestada", label: "No contestada", key: "2" },
  { value: "ocupado", label: "Ocupado", key: "3" },
  { value: "reagendar", label: "Reagendar", key: "4" },
  { value: "numero_erroneo", label: "Número erróneo", key: "5" },
  { value: "no_interesado", label: "No interesado", key: "6" },
];

function formatDuration(seconds: number) {
  const m = Math.floor(seconds / 60)
    .toString()
    .padStart(2, "0");
  const s = (seconds % 60).toString().padStart(2, "0");
  return `${m}:${s}`;
}

export default function CallQueuePage() {
  const {
    current,
    elapsedSeconds,
    fetchNext,
    isFetchingNext,
    finish,
    isFinishing,
  } = useCallQueue();
  const [resultado, setResultado] = useState<CallResultado | null>(null);
  const [observaciones, setObservaciones] = useState("");

  // Keyboard-first: number keys pick the outcome, Ctrl+Enter saves — an
  // operator can go through an entire call without touching the mouse.
  useEffect(() => {
    function onKeyDown(e: KeyboardEvent) {
      if (!current) return;
      const match = resultados.find((r) => r.key === e.key);
      if (match && document.activeElement?.tagName !== "TEXTAREA") {
        setResultado(match.value);
      }
      if (e.key === "Enter" && e.ctrlKey && resultado) {
        handleFinish();
      }
    }
    window.addEventListener("keydown", onKeyDown);
    return () => window.removeEventListener("keydown", onKeyDown);
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [current, resultado, observaciones]);

  function handleFinish() {
    if (!resultado) return;
    finish({ resultado, observaciones });
    setResultado(null);
    setObservaciones("");
  }

  if (!current) {
    return (
      <div className="flex flex-1 flex-col items-center justify-center gap-6 py-24">
        <p className="text-muted-foreground">
          Presioná el botón para recibir el siguiente contacto de la cola.
        </p>
        <Button
          size="lg"
          className="h-16 px-10 text-lg"
          onClick={() => fetchNext()}
          disabled={isFetchingNext}
        >
          <PhoneCall className="mr-2 size-5" />
          {isFetchingNext ? "Buscando..." : "Siguiente contacto"}
        </Button>
      </div>
    );
  }

  return (
    <motion.div
      initial={{ opacity: 0, y: 8 }}
      animate={{ opacity: 1, y: 0 }}
      transition={{ duration: 0.2 }}
      className="mx-auto max-w-2xl space-y-6"
    >
      <Card>
        <CardHeader className="flex flex-row items-center justify-between">
          <CardTitle className="text-xl">{current.contact.nombre}</CardTitle>
          <span className="rounded-full bg-secondary px-3 py-1 text-sm font-mono tabular-nums">
            {formatDuration(elapsedSeconds)}
          </span>
        </CardHeader>
        <CardContent className="space-y-4">
          <dl className="grid grid-cols-2 gap-3 text-sm">
            <div>
              <dt className="text-muted-foreground">Teléfono</dt>
              <dd className="text-lg font-semibold">
                {current.contact.telefono}
              </dd>
            </div>
            <div>
              <dt className="text-muted-foreground">DNI</dt>
              <dd>{current.contact.dni ?? "—"}</dd>
            </div>
            <div>
              <dt className="text-muted-foreground">Dirección</dt>
              <dd>{current.contact.direccion ?? "—"}</dd>
            </div>
            <div>
              <dt className="text-muted-foreground">Cliente</dt>
              <dd>{current.contact.cliente ?? "—"}</dd>
            </div>
          </dl>
          {current.contact.observaciones && (
            <div className="rounded-md bg-muted p-3 text-sm">
              {current.contact.observaciones}
            </div>
          )}
        </CardContent>
      </Card>

      <Card>
        <CardHeader>
          <CardTitle className="text-base">Resultado de la llamada</CardTitle>
        </CardHeader>
        <CardContent className="space-y-4">
          <div className="grid grid-cols-2 gap-2 sm:grid-cols-3">
            {resultados.map((r) => (
              <Button
                key={r.value}
                variant={resultado === r.value ? "default" : "outline"}
                onClick={() => setResultado(r.value)}
              >
                <span className="mr-1.5 rounded bg-black/10 px-1 text-xs">
                  {r.key}
                </span>
                {r.label}
              </Button>
            ))}
          </div>
          <Textarea
            placeholder="Observaciones (opcional)"
            value={observaciones}
            onChange={(e) => setObservaciones(e.target.value)}
          />
          <Button
            className="w-full"
            size="lg"
            disabled={!resultado || isFinishing}
            onClick={handleFinish}
          >
            {isFinishing
              ? "Guardando..."
              : "Guardar y pasar al siguiente (Ctrl+Enter)"}
          </Button>
        </CardContent>
      </Card>
    </motion.div>
  );
}
