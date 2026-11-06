import { useRef } from "react";

import { useCamposDoEscritorio } from "../../api/campos";
import { ErroPerto } from "../erro-perto";
import { TIPOS_NA_FORMULA, rotuloDoSeletor } from "./config";

interface Props {
  expressao: string;
  // o próprio campo não entra na própria fórmula
  campoId: string | undefined;
  erro: string | undefined;
  aoMudar: (expressao: string) => void;
}

// a expressão cita outro campo como {id}; o seletor insere onde estava o cursor, ou no fim
export function FormulaDoCampo({ expressao, campoId, erro, aoMudar }: Props) {
  // o seletor tira o foco da caixa: guarda a última seleção feita nela
  const cursor = useRef<{ inicio: number; fim: number }>(undefined);
  const inserir = (id: string) => {
    const { inicio, fim } = cursor.current ?? { inicio: expressao.length, fim: expressao.length };
    cursor.current = undefined;
    aoMudar(`${expressao.slice(0, inicio)}{${id}}${expressao.slice(fim)}`);
  };
  return (
    <div className="flex flex-col gap-2">
      <label className="flex flex-col gap-1 text-[13px] font-medium">
        Expressão
        <textarea
          value={expressao}
          maxLength={500}
          rows={3}
          aria-invalid={erro !== undefined}
          onChange={(e) => aoMudar(e.target.value)}
          onSelect={(e) => {
            const { selectionStart, selectionEnd } = e.currentTarget;
            cursor.current = { inicio: selectionStart, fim: selectionEnd };
          }}
          className="rounded-md border border-input bg-card px-2 py-1 font-mono text-[13px] font-normal aria-invalid:border-destructive"
        />
      </label>
      <ErroPerto texto={erro} />
      <InserirCampo campoId={campoId} aoInserir={inserir} />
      <p className="text-xs text-muted-foreground">
        Use números, + - * /, parênteses e campos de número, moeda, avaliação ou progresso.
      </p>
    </div>
  );
}

function InserirCampo(p: { campoId: string | undefined; aoInserir: (id: string) => void }) {
  const campos = useCamposDoEscritorio(false);
  const numericos = (campos.data ?? []).filter(
    (c) => c.id !== p.campoId && TIPOS_NA_FORMULA.includes(c.tipo),
  );
  const vazio = "Nenhum campo de número para citar";
  return (
    <select
      aria-label="Inserir campo na fórmula"
      value=""
      disabled={numericos.length === 0}
      onChange={(e) => p.aoInserir(e.target.value)}
      className="h-8 self-start rounded-md border border-input bg-card px-2 text-[13px]"
    >
      <option value="">{rotuloDoSeletor(campos, numericos.length, vazio, "Inserir campo")}</option>
      {numericos.map((c) => (
        <option key={c.id} value={c.id}>
          {c.nome}
        </option>
      ))}
    </select>
  );
}
