"use client";

import { useState } from "react";

import { EstadoBadge } from "@/components/contacts/estado-badge";
import { Input } from "@/components/ui/input";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import { Skeleton } from "@/components/ui/skeleton";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import { useContacts } from "@/hooks/use-contacts";
import type { ContactEstado } from "@/types/contact";

const estados: { value: ContactEstado | "todos"; label: string }[] = [
  { value: "todos", label: "Todos los estados" },
  { value: "pendiente", label: "Pendiente" },
  { value: "en_gestion", label: "En gestión" },
  { value: "contactado", label: "Contactado" },
  { value: "no_contactar", label: "No contactar" },
  { value: "cliente", label: "Cliente" },
];

export default function ContactsPage() {
  const [search, setSearch] = useState("");
  const [estado, setEstado] = useState<string>("todos");

  const { data, isLoading } = useContacts({
    search: search || undefined,
    estado: estado === "todos" ? undefined : estado,
    page: 1,
    page_size: 50,
  });

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-2xl font-semibold tracking-tight">Contactos</h1>
          <p className="text-sm text-muted-foreground">
            {data ? `${data.total} contactos` : "Cargando..."}
          </p>
        </div>
      </div>

      <div className="flex gap-3">
        <Input
          placeholder="Buscar por nombre, teléfono o DNI..."
          value={search}
          onChange={(e) => setSearch(e.target.value)}
          className="max-w-sm"
        />
        <Select value={estado} onValueChange={setEstado}>
          <SelectTrigger className="w-48">
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            {estados.map((e) => (
              <SelectItem key={e.value} value={e.value}>
                {e.label}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
      </div>

      <div className="rounded-md border bg-background">
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead>Nombre</TableHead>
              <TableHead>Teléfono</TableHead>
              <TableHead>Localidad</TableHead>
              <TableHead>Estado</TableHead>
              <TableHead>Cargado</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {isLoading ? (
              Array.from({ length: 6 }).map((_, i) => (
                <TableRow key={i}>
                  <TableCell colSpan={5}>
                    <Skeleton className="h-6 w-full" />
                  </TableCell>
                </TableRow>
              ))
            ) : data?.items.length ? (
              data.items.map((c) => (
                <TableRow key={c.id}>
                  <TableCell className="font-medium">{c.nombre}</TableCell>
                  <TableCell>{c.telefono}</TableCell>
                  <TableCell>{c.localidad ?? "—"}</TableCell>
                  <TableCell>
                    <EstadoBadge estado={c.estado} />
                  </TableCell>
                  <TableCell className="text-muted-foreground">
                    {new Date(c.fecha_carga).toLocaleDateString("es-AR")}
                  </TableCell>
                </TableRow>
              ))
            ) : (
              <TableRow>
                <TableCell
                  colSpan={5}
                  className="py-10 text-center text-muted-foreground"
                >
                  No se encontraron contactos.
                </TableCell>
              </TableRow>
            )}
          </TableBody>
        </Table>
      </div>
    </div>
  );
}
