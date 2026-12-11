import { cn } from "cn";

import type { BuscaDoAgente } from "../busca";

const ABAS: { aba: Aba; rotulo: string }[] = [
  { aba: undefined, rotulo: "Configuração" },
  { aba: "atendimentos", rotulo: "Atendimentos" },
  { aba: "identidade", rotulo: "Identidade do escritório" },
  { aba: "ensinar", rotulo: "Ensinar" },
];

type Aba = BuscaDoAgente["aba"];

interface Props {
  aba: Aba;
  aoMudar: (mudanca: Partial<BuscaDoAgente>) => void;
}

// trocar de aba limpa o filtro e o atendimento aberto; o agente criado aberto continua (spec 029)
export function AbasDoAgente({ aba, aoMudar }: Props) {
  return (
    <nav aria-label="Seções do agente" className="flex gap-1 border-b">
      {ABAS.map((item) => (
        <button
          key={item.rotulo}
          type="button"
          aria-current={aba === item.aba ? "page" : undefined}
          onClick={() =>
            aoMudar({
              aba: item.aba,
              resultado: undefined,
              conversa: undefined,
              atendimento: undefined,
            })
          }
          className={cn(
            "-mb-px h-10 border-b-2 px-3 text-sm focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none",
            aba === item.aba
              ? "border-canal-acento font-medium text-foreground"
              : "border-transparent text-muted-foreground hover:text-foreground",
          )}
        >
          {item.rotulo}
        </button>
      ))}
    </nav>
  );
}
