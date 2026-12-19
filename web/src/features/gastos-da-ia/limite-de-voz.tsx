import { useState, type FormEvent } from "react";

import { Button } from "@/ui/button";
import { Input } from "@/ui/input";
import { Label } from "@/ui/label";

import { useDefinirLimiteVoz, useLimiteVoz } from "./api";

const dolar = (centavos: number) =>
  (centavos / 100).toLocaleString("pt-BR", { style: "currency", currency: "USD" });

export function LimiteDeVoz() {
  const consulta = useLimiteVoz();
  if (consulta.isError)
    return <p className="text-sm text-destructive">Não deu para ler o limite de voz.</p>;
  if (!consulta.data) return null;
  return (
    <Form
      key={consulta.data.limiteCentavos}
      gasto={consulta.data.gastoHojeCentavos}
      limite={consulta.data.limiteCentavos}
    />
  );
}

function Form({ gasto, limite }: { gasto: number; limite: number }) {
  const definir = useDefinirLimiteVoz();
  const [valor, setValor] = useState(String(limite / 100));
  const salvar = (e: FormEvent) => {
    e.preventDefault();
    const n = Number(valor.replace(",", "."));
    if (valor.trim() !== "" && Number.isFinite(n) && n >= 0 && n <= 10000) definir.mutate(n);
  };
  return (
    <section className="space-y-2">
      <h2 className="text-sm font-semibold">Voz ao vivo</h2>
      <p className="text-sm tabular-nums">
        Hoje: {dolar(gasto)} de {limite > 0 ? dolar(limite) : "sem limite"}
      </p>
      <form onSubmit={salvar} className="flex flex-wrap items-end gap-2">
        <div className="space-y-1">
          <Label htmlFor="limite-voz">Limite diário de voz (US$, 0 = sem limite)</Label>
          <Input
            id="limite-voz"
            inputMode="decimal"
            value={valor}
            onChange={(e) => setValor(e.target.value)}
            className="h-9 w-36"
          />
        </div>
        <Button type="submit" disabled={definir.isPending}>
          {definir.isPending ? "Salvando…" : "Salvar limite"}
        </Button>
        <span role="status" className="text-xs text-muted-foreground">
          {definir.isError
            ? "Não deu para gravar o limite."
            : definir.isSuccess
              ? "Limite gravado."
              : ""}
        </span>
      </form>
    </section>
  );
}
