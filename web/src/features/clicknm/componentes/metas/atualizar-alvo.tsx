import { useState, type FormEvent } from "react";

import { lerNumeroDigitado } from "@/ui/numero";

import { useAtualizarAlvo } from "../../api/alvos-de-metas";
import type { AlvoDaMeta } from "../../api/metas";
import { erroDosCampos, paraTexto } from "../../metas";
import { ErroPerto } from "../erro-perto";
import { BotoesDoFormulario, CAMPO, Campo } from "./partes";

// número e moeda gravam o valor atual; sim/não grava feito; a nota vai para o histórico
export function AtualizarAlvo({ alvo, aoFechar }: { alvo: AlvoDaMeta; aoFechar: () => void }) {
  const [atual, setAtual] = useState(paraTexto(alvo.atual));
  const [feito, setFeito] = useState(alvo.feito ?? false);
  const [nota, setNota] = useState("");
  const atualizar = useAtualizarAlvo(alvo.id);
  const erros = erroDosCampos(atualizar.error, ["atual", "nota"]);
  const doCampo = (campo: string) => (erros.campo === campo ? erros.texto : undefined);
  const simNao = alvo.tipo === "sim_nao";
  const valor = lerNumeroDigitado(atual);
  const enviar = (e: FormEvent) => {
    e.preventDefault();
    if (!simNao && valor === undefined) return;
    const comNota = nota.trim() === "" ? {} : { nota: nota.trim() };
    const corpo = simNao ? { feito, ...comNota } : { atual: valor, ...comNota };
    atualizar.mutate(corpo, { onSuccess: aoFechar });
  };
  return (
    <form
      onSubmit={enviar}
      aria-label={`Atualizar ${alvo.nome}`}
      className="flex flex-col gap-2 text-[13px]"
    >
      {simNao ? (
        <label className="flex items-center gap-1.5">
          <input type="checkbox" checked={feito} onChange={(e) => setFeito(e.target.checked)} />
          Feito
        </label>
      ) : (
        <ValorAtual valor={atual} aoMudar={setAtual} erro={doCampo("atual")} />
      )}
      <Nota valor={nota} aoMudar={setNota} erro={doCampo("nota")} />
      <ErroPerto texto={erros.campo === undefined ? erros.texto : undefined} />
      <BotoesDoFormulario
        rotulo="Gravar atualização"
        desligado={atualizar.isPending || (!simNao && valor === undefined)}
        aoCancelar={aoFechar}
      />
    </form>
  );
}

function ValorAtual(p: { valor: string; aoMudar: (v: string) => void; erro: string | undefined }) {
  return (
    <Campo rotulo="Valor atual" erro={p.erro}>
      <input
        aria-label="Valor atual"
        inputMode="decimal"
        value={p.valor}
        onChange={(e) => p.aoMudar(e.target.value)}
        aria-invalid={p.erro !== undefined}
        className={`${CAMPO} w-32 text-right tabular-nums`}
      />
    </Campo>
  );
}

function Nota(p: { valor: string; aoMudar: (v: string) => void; erro: string | undefined }) {
  return (
    <Campo rotulo="Nota (opcional)" erro={p.erro}>
      <textarea
        aria-label="Nota da atualização"
        value={p.valor}
        maxLength={1000}
        rows={2}
        onChange={(e) => p.aoMudar(e.target.value)}
        className="rounded-md border border-input bg-card px-2 py-1.5"
      />
    </Campo>
  );
}
