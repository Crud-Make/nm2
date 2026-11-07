import { useState } from "react";

import { Button } from "@/ui/button";

import { useCamposDaLista } from "../../api/campos-valores";
import type { Pergunta, TipoPergunta } from "../../api/formularios";
import { ErroPerto } from "../erro-perto";
import { EditorDaPergunta } from "./editor-da-pergunta";
import type { ErroLocalizado } from "./erro-do-formulario";
import { consertar, mover, novaPergunta, ROTULO_DO_TIPO, TIPOS } from "./modelo";

interface Props {
  listaId: string;
  perguntas: Pergunta[];
  erro: ErroLocalizado | undefined;
  aoMudar: (perguntas: Pergunta[]) => void;
}

const MAXIMO = 50;

export function AbaMontar({ listaId, perguntas, erro, aoMudar }: Props) {
  const campos = useCamposDaLista(listaId);
  const mudar = (novas: Pergunta[]) => aoMudar(consertar(novas));
  const trocar = (i: number, p: Pergunta) => mudar(perguntas.map((x, j) => (j === i ? p : x)));
  return (
    <div className="flex flex-col gap-3">
      {campos.isError && (
        <ErroPerto texto="Não foi possível carregar os campos da lista; os destinos de campo ficam de fora." />
      )}
      {perguntas.length === 0 && (
        <p className="text-[13px] text-muted-foreground">
          Nenhuma pergunta ainda. Acrescente a primeira abaixo.
        </p>
      )}
      <ol className="flex flex-col gap-3">
        {perguntas.map((p, i) => (
          <EditorDaPergunta
            key={p.id}
            pergunta={p}
            indice={i}
            perguntas={perguntas}
            campos={campos.data ?? []}
            erro={erro?.pergunta === i ? erro.texto : undefined}
            aoMudar={(nova) => trocar(i, nova)}
            aoMover={(passo) => mudar(mover(perguntas, i, passo))}
            aoTirar={() => mudar(perguntas.filter((_, j) => j !== i))}
          />
        ))}
      </ol>
      {perguntas.length < MAXIMO && (
        <Acrescentar
          aoAcrescentar={(tipo) => mudar([...perguntas, novaPergunta(tipo, perguntas)])}
        />
      )}
    </div>
  );
}

function Acrescentar({ aoAcrescentar }: { aoAcrescentar: (tipo: TipoPergunta) => void }) {
  const [tipo, setTipo] = useState<TipoPergunta>("texto_curto");
  return (
    <div className="flex flex-wrap items-end gap-2 border-t pt-3">
      <label className="flex flex-col gap-1 text-[13px]">
        Tipo da pergunta nova
        <select
          className="h-10 rounded-lg border border-input bg-card px-2 text-sm"
          value={tipo}
          onChange={(e) => setTipo(TIPOS.find((t) => t === e.target.value) ?? "texto_curto")}
        >
          {TIPOS.map((t) => (
            <option key={t} value={t}>
              {ROTULO_DO_TIPO[t]}
            </option>
          ))}
        </select>
      </label>
      <Button variante="contorno" onClick={() => aoAcrescentar(tipo)}>
        Acrescentar pergunta
      </Button>
    </div>
  );
}
