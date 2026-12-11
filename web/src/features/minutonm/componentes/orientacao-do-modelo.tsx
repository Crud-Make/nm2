import { useState } from "react";

import { Button } from "@/ui/button";
import { Label } from "@/ui/label";

import type { ModeloDePeca } from "../api/arquivos";
import { useOrientarModelo } from "../api/habilidades";

// a habilidade do próprio modelo: entra só quando a minuta usa este modelo
export function OrientacaoDoModelo({ modelo }: { modelo: ModeloDePeca }) {
  const orientar = useOrientarModelo();
  const atual = modelo.orientacao ?? "";
  const [texto, setTexto] = useState(atual);
  const campo = `orientacao-modelo-${modelo.id}`;
  return (
    <div className="w-full space-y-1">
      <Label htmlFor={campo}>Orientação do modelo</Label>
      <textarea
        id={campo}
        maxLength={4000}
        rows={2}
        placeholder="Ex.: sempre pedir justiça gratuita no fecho"
        className="w-full rounded-lg border border-input bg-card px-3 py-2 text-sm focus-visible:border-ring focus-visible:ring-2 focus-visible:ring-ring/30 focus-visible:outline-none"
        value={texto}
        onChange={(e) => setTexto(e.target.value)}
      />
      <div className="flex items-center gap-3">
        <Button
          variante="contorno"
          className="h-8"
          disabled={texto === atual || orientar.isPending}
          onClick={() =>
            orientar.mutate({ id: modelo.id, orientacao: texto.trim() })
          }
        >
          {orientar.isPending ? "Gravando…" : "Gravar orientação"}
        </Button>
        {orientar.isSuccess && texto.trim() === atual && (
          <p role="status" className="text-sm text-muted-foreground">
            Orientação gravada.
          </p>
        )}
        {orientar.isError && (
          <p role="alert" className="text-sm text-destructive">
            Não foi possível gravar a orientação.
          </p>
        )}
      </div>
    </div>
  );
}
