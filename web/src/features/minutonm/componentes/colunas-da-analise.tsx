import { useState } from "react";

import { Button } from "@/ui/button";
import { Input } from "@/ui/input";
import { Label } from "@/ui/label";

export const MAXIMO_DE_COLUNAS = 10;
const TAMANHO_DA_COLUNA = 40;

interface Props {
  colunas: string[];
  aoMudar: (colunas: string[]) => void;
}

function motivoParaRecusar(nova: string, colunas: string[]): string | null {
  if (nova === "") return null;
  if (colunas.some((c) => c.toLowerCase() === nova.toLowerCase())) {
    return "Essa coluna já está na tabela.";
  }
  return null;
}

// cada coluna é uma pergunta que toda Análise responde (ex.: risco, prazo, valor da causa)
export function ColunasDaAnalise({ colunas, aoMudar }: Props) {
  const [texto, setTexto] = useState("");
  const nova = texto.trim();
  const cheio = colunas.length >= MAXIMO_DE_COLUNAS;
  const recusa = motivoParaRecusar(nova, colunas);
  const pode = nova !== "" && recusa === null && !cheio;
  const incluir = () => {
    if (!pode) return;
    aoMudar([...colunas, nova]);
    setTexto("");
  };
  return (
    <div className="space-y-2">
      <Label htmlFor="coluna-da-analise">
        Colunas da tabela ({colunas.length} de até {MAXIMO_DE_COLUNAS})
      </Label>
      <div className="flex gap-2">
        <Input
          id="coluna-da-analise"
          maxLength={TAMANHO_DA_COLUNA}
          placeholder="Risco, prazo, valor da causa"
          value={texto}
          disabled={cheio}
          onChange={(e) => setTexto(e.target.value)}
          onKeyDown={(e) => {
            if (e.key !== "Enter") return;
            e.preventDefault();
            incluir();
          }}
        />
        <Button variante="contorno" disabled={!pode} onClick={incluir}>
          Incluir coluna
        </Button>
      </div>
      {recusa !== null && <p className="text-sm text-destructive">{recusa}</p>}
      <ColunasEscolhidas colunas={colunas} aoMudar={aoMudar} />
    </div>
  );
}

function ColunasEscolhidas({ colunas, aoMudar }: Props) {
  if (colunas.length === 0) {
    return (
      <p className="text-sm text-muted-foreground">
        Inclua ao menos uma coluna: o que cada Análise deve responder.
      </p>
    );
  }
  return (
    <ul className="flex flex-wrap gap-2" aria-label="Colunas escolhidas">
      {colunas.map((c) => (
        <li
          key={c}
          className="inline-flex items-center gap-1 rounded-md border border-border py-0.5 pr-1 pl-2 text-sm"
        >
          {c}
          <Button
            variante="fantasma"
            className="h-6 px-2"
            aria-label={`Tirar a coluna ${c}`}
            onClick={() => aoMudar(colunas.filter((x) => x !== c))}
          >
            Tirar
          </Button>
        </li>
      ))}
    </ul>
  );
}
