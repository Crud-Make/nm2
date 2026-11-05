import { useState } from "react";

import { Button } from "@/ui/button";
import { Input } from "@/ui/input";

import { type PainelPosVenda, useSalvarNascimento } from "../api/pos-venda";

type Pessoa = PainelPosVenda["semNascimento"][number];

function Linha({ pessoa }: { pessoa: Pessoa }) {
  const salvar = useSalvarNascimento();
  const [data, setData] = useState("");
  return (
    <div className="min-w-0 space-y-2 rounded-md bg-muted p-2.5">
      <p className="truncate text-sm">{pessoa.nome}</p>
      <div className="flex items-center gap-2">
        <Input
          type="date"
          aria-label={`Data de nascimento de ${pessoa.nome}`}
          value={data}
          onChange={(e) => setData(e.target.value)}
          className="h-8 min-w-0 flex-1 text-xs"
        />
        <Button
          variante="contorno"
          className="h-8 shrink-0"
          disabled={data === "" || salvar.isPending}
          onClick={() => salvar.mutate({ clienteId: pessoa.clienteId, nascimento: data })}
        >
          {salvar.isPending ? "Salvando…" : "Salvar"}
        </Button>
      </div>
      {salvar.isError && (
        <p role="alert" className="text-xs text-destructive">
          Não foi possível salvar a data. Tente de novo.
        </p>
      )}
    </div>
  );
}

// preencher ali mesmo, sem abrir pasta por pasta (spec 039, item 18)
export function SemNascimento({ pessoas }: { pessoas: Pessoa[] }) {
  const [tudo, setTudo] = useState(false);
  const mostrar = tudo ? pessoas : pessoas.slice(0, 5);
  return (
    <section className="min-w-0 rounded-lg border bg-card p-4">
      <div className="mb-1 flex items-center gap-2">
        <h3 className="truncate text-sm font-medium">Sem data de nascimento</h3>
        <span className="ml-auto shrink-0 text-lg leading-none font-semibold text-atencao tabular-nums">
          {pessoas.length}
        </span>
      </div>
      <p className="mb-3 text-xs text-muted-foreground">
        Enquanto a data faltar, estas pessoas não aparecem no aniversário. Dá para preencher aqui
        mesmo.
      </p>
      <div className="flex flex-col gap-2">
        {mostrar.map((p) => (
          <Linha key={p.clienteId} pessoa={p} />
        ))}
        {pessoas.length > 5 && (
          <button
            type="button"
            onClick={() => setTudo((t) => !t)}
            className="px-0.5 text-left text-xs text-canal-acento-texto hover:underline"
          >
            {tudo ? "Mostrar menos" : `Ver os outros ${pessoas.length - 5}`}
          </button>
        )}
      </div>
    </section>
  );
}
