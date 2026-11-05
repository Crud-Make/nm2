import { useState } from "react";

import { ErroDaApi } from "@/api/erro";
import { Button } from "@/ui/button";
import { Input } from "@/ui/input";

import { useApagarAnexo, useRenomearAnexo, type Anexo } from "../api/anexos";
import { Icone } from "./icones";

type Props = { pastaId: string; anexo: Anexo; aoFechar: () => void };
const BOTAO = "grid size-7 place-items-center rounded-lg hover:bg-pairar";

// abrir, renomear e apagar: os três do menu do anexo no NM ONE (DemandaDoCliente.tsx:197-207)
export function BotoesDoAnexo(p: {
  nome: string;
  aoAbrir: () => void;
  aoRenomear: () => void;
  aoApagar: () => void;
}) {
  return (
    <div className="flex shrink-0 items-center gap-1">
      <button type="button" aria-label={`Abrir ${p.nome}`} className={BOTAO} onClick={p.aoAbrir}>
        <Icone nome="pastaAberta" classe="size-3.5" />
      </button>
      <button
        type="button"
        aria-label={`Renomear ${p.nome}`}
        className={BOTAO}
        onClick={p.aoRenomear}
      >
        <Icone nome="caneta" classe="size-3.5" />
      </button>
      <button
        type="button"
        aria-label={`Apagar ${p.nome}`}
        className={`${BOTAO} text-muted-foreground hover:text-destructive`}
        onClick={p.aoApagar}
      >
        <Icone nome="lixeira" classe="size-3.5" />
      </button>
    </div>
  );
}

const VAZIO = "O nome não pode ficar vazio";

function useGravarNome({ pastaId, anexo, aoFechar }: Props) {
  const renomear = useRenomearAnexo(pastaId);
  const [nome, setNome] = useState(anexo.nome);
  const [erro, setErro] = useState<string>();
  const gravar = () => {
    if (renomear.isPending) return;
    const limpo = nome.trim();
    if (limpo === "") return setErro(VAZIO);
    if (limpo === anexo.nome) return aoFechar();
    renomear.mutate(
      { id: anexo.id, nome: limpo },
      {
        onSuccess: aoFechar,
        onError: (e) =>
          setErro(
            e instanceof ErroDaApi && e.status === 422 ? VAZIO : "Não foi possível renomear.",
          ),
      },
    );
  };
  return { nome, setNome, erro, gravar, pendente: renomear.isPending };
}

// nome vazio é recusado com a mensagem do NM ONE (cenário 30); Esc desiste
export function RenomearAnexo(props: Props) {
  const { nome, setNome, erro, gravar, pendente } = useGravarNome(props);
  return (
    <div>
      <Input
        aria-label="Nome do documento"
        autoFocus
        value={nome}
        className="h-7 text-xs"
        onChange={(e) => setNome(e.target.value)}
        onKeyDown={(e) => {
          if (e.key === "Enter") gravar();
          if (e.key === "Escape") props.aoFechar();
        }}
        onBlur={gravar}
        disabled={pendente}
      />
      {erro !== undefined && (
        <p role="alert" className="text-xs text-destructive">
          {erro}
        </p>
      )}
    </div>
  );
}

export function ConfirmarApagarAnexo({ pastaId, anexo, aoFechar }: Props) {
  const apagar = useApagarAnexo(pastaId);
  return (
    <div className="fixed inset-0 z-50 grid place-items-center bg-black/40 p-4">
      <div
        onKeyDown={(e) => e.key === "Escape" && aoFechar()}
        role="dialog"
        aria-modal="true"
        aria-labelledby="titulo-apagar-anexo"
        className="w-full max-w-sm space-y-3 rounded-xl border bg-card p-5 shadow-lg"
      >
        <h2 id="titulo-apagar-anexo" className="font-semibold">
          Apagar “{anexo.nome}”?
        </h2>
        <p className="text-sm text-muted-foreground">
          O arquivo sai da pasta do cliente e não dá para recuperar aqui. O item do barema ligado
          volta a pendente.
        </p>
        {apagar.isError && (
          <p role="alert" className="text-sm text-destructive">
            Não foi possível apagar o documento. Tente de novo.
          </p>
        )}
        <div className="flex justify-end gap-2 pt-2">
          <Button variante="contorno" autoFocus onClick={aoFechar}>
            Cancelar
          </Button>
          <Button
            className="bg-destructive text-white hover:bg-destructive/90"
            disabled={apagar.isPending}
            onClick={() => apagar.mutate(anexo.id, { onSuccess: aoFechar })}
          >
            <Icone nome="lixeira" /> Apagar
          </Button>
        </div>
      </div>
    </div>
  );
}
