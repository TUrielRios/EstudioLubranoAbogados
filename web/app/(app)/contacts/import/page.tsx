"use client";

import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useRef, useState } from "react";
import { toast } from "sonner";

import { Button } from "@/components/ui/button";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import { confirmImport, previewImport } from "@/services/contacts";
import { ApiError } from "@/types/api";
import type { ImportPreviewResponse } from "@/types/contact";

export default function ImportContactsPage() {
  const [preview, setPreview] = useState<ImportPreviewResponse | null>(null);
  const fileInputRef = useRef<HTMLInputElement>(null);
  const queryClient = useQueryClient();

  const previewMutation = useMutation({
    mutationFn: previewImport,
    onSuccess: setPreview,
    onError: (err) =>
      toast.error(err instanceof ApiError ? err.message : "Error al leer el archivo"),
  });

  const confirmMutation = useMutation({
    mutationFn: () => confirmImport(preview!.import_session_id),
    onSuccess: (res) => {
      toast.success(
        `Se importaron ${res.imported} contactos (${res.skipped} omitidos, ${res.errors} con errores)`,
      );
      setPreview(null);
      if (fileInputRef.current) fileInputRef.current.value = "";
      queryClient.invalidateQueries({ queryKey: ["contacts"] });
      queryClient.invalidateQueries({ queryKey: ["dashboard"] });
    },
    onError: (err) =>
      toast.error(err instanceof ApiError ? err.message : "Error al importar"),
  });

  function handleFileChange(e: React.ChangeEvent<HTMLInputElement>) {
    const file = e.target.files?.[0];
    if (file) previewMutation.mutate(file);
  }

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-2xl font-semibold tracking-tight">
          Importar contactos desde Excel
        </h1>
        <p className="text-sm text-muted-foreground">
          Columnas esperadas: Nombre, Dirección, Localidad, Teléfono,
          Observaciones, DNI, Cliente.
        </p>
      </div>

      <Card>
        <CardHeader>
          <CardTitle className="text-base">1. Subir archivo</CardTitle>
          <CardDescription>Formato .xlsx</CardDescription>
        </CardHeader>
        <CardContent>
          <input
            ref={fileInputRef}
            type="file"
            accept=".xlsx"
            onChange={handleFileChange}
            disabled={previewMutation.isPending}
            className="text-sm"
          />
        </CardContent>
      </Card>

      {preview && (
        <Card>
          <CardHeader>
            <CardTitle className="text-base">2. Vista previa</CardTitle>
            <CardDescription>
              {preview.total_rows} filas · {preview.valid_rows} válidas ·{" "}
              {preview.duplicate_rows} duplicadas · {preview.invalid_rows} con
              errores
            </CardDescription>
          </CardHeader>
          <CardContent className="space-y-4">
            {preview.sample.length > 0 && (
              <div className="rounded-md border">
                <Table>
                  <TableHeader>
                    <TableRow>
                      <TableHead>Fila</TableHead>
                      <TableHead>Nombre</TableHead>
                      <TableHead>Teléfono</TableHead>
                      <TableHead>DNI</TableHead>
                    </TableRow>
                  </TableHeader>
                  <TableBody>
                    {preview.sample.map((row, i) => (
                      <TableRow key={i}>
                        <TableCell>{String(row.row_number ?? "")}</TableCell>
                        <TableCell>{String(row.nombre ?? "")}</TableCell>
                        <TableCell>{String(row.telefono ?? "")}</TableCell>
                        <TableCell>{String(row.dni ?? "—")}</TableCell>
                      </TableRow>
                    ))}
                  </TableBody>
                </Table>
              </div>
            )}

            {preview.errors.length > 0 && (
              <div className="space-y-1 text-sm text-destructive">
                {preview.errors.slice(0, 10).map((e) => (
                  <p key={e.row}>
                    Fila {e.row}: {e.message}
                  </p>
                ))}
                {preview.errors.length > 10 && (
                  <p>y {preview.errors.length - 10} errores más...</p>
                )}
              </div>
            )}

            <div className="flex gap-2">
              <Button
                onClick={() => confirmMutation.mutate()}
                disabled={confirmMutation.isPending || preview.valid_rows === 0}
              >
                {confirmMutation.isPending
                  ? "Importando..."
                  : `Confirmar importación de ${preview.valid_rows} contactos`}
              </Button>
              <Button variant="outline" onClick={() => setPreview(null)}>
                Cancelar
              </Button>
            </div>
          </CardContent>
        </Card>
      )}
    </div>
  );
}
