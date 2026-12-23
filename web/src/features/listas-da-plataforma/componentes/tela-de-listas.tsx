import { cn } from "cn";
import { useState } from "react";

import type { TipoDeLista } from "../api/listas";
import { UmaLista } from "./uma-lista";

const LISTAS: { tipo: TipoDeLista; nome: string; explicacao: string }[] = [
  {
    tipo: "area_direito",
    nome: "Áreas do direito",
    explicacao: "Como os clientes são separados na Controladoria.",
  },
  {
    tipo: "tipo_audiencia",
    nome: "Tipos de audiência",
    explicacao: "O que aparece ao cadastrar uma audiência.",
  },
  {
    tipo: "motivo_perda",
    nome: "Motivos de perda",
    explicacao: "As respostas ao marcar um lead como perdido.",
  },
];

export function TelaDeListas({ admin }: { admin: boolean }) {
  const [tipo, setTipo] = useState<TipoDeLista>("area_direito");
  if (!admin)
    return (
      <div className="mx-auto max-w-md p-4 text-center">
        <p className="text-sm font-medium">Esta parte é só do administrador</p>
        <p className="mt-1 text-sm text-muted-foreground">
          Quem administra a conta escolhe as opções das listas.
        </p>
      </div>
    );
  const explicacao = LISTAS.find((l) => l.tipo === tipo)?.explicacao ?? "";
  return (
    <div className="mx-auto max-w-3xl space-y-3 px-4 pt-3 pb-4">
      <div>
        <h1 className="text-xl font-semibold">Listas da plataforma</h1>
        <p className="mt-0.5 text-xs text-muted-foreground">
          Marque o que o escritório usa, mude o nome do que chama diferente e
          acrescente o que faltar. O que ficar desmarcado some das telas, sem
          apagar nada do que já existe.
        </p>
      </div>
      <div role="tablist" className="flex gap-1 border-b">
        {LISTAS.map((l) => (
          <button
            key={l.tipo}
            type="button"
            role="tab"
            aria-selected={tipo === l.tipo}
            onClick={() => setTipo(l.tipo)}
            className={cn(
              "-mb-px h-9 border-b-2 px-3 text-[13px]",
              tipo === l.tipo
                ? "border-primary font-medium"
                : "border-transparent text-muted-foreground",
            )}
          >
            {l.nome}
          </button>
        ))}
      </div>
      <UmaLista key={tipo} tipo={tipo} explicacao={explicacao} />
    </div>
  );
}
