import { useState } from "react";

import { Button } from "@/ui/button";

import type { CampoEmVigor } from "../../api/campos";
import { useCamposDaLista } from "../../api/campos-valores";
import type { Pergunta, TipoPergunta } from "../../api/formularios";
import { ErroPerto } from "../erro-perto";
import { EditorDaPergunta } from "./editor-da-pergunta";
import type { ErroLocalizado } from "./erro-do-formulario";
import { consertar, novaPergunta, ROTULO_DO_TIPO, TIPOS } from "./modelo";
import { emOrdem, moverNaPagina, porPagina, ultimaPagina, type GrupoDaPagina } from "./paginas";

interface Props {
  listaId: string;
  perguntas: Pergunta[];
  erro: ErroLocalizado | undefined;
  aoMudar: (perguntas: Pergunta[]) => void;
}

const MAXIMO = 50;

export function AbaMontar({ listaId, perguntas, erro, aoMudar }: Props) {
  const campos = useCamposDaLista(listaId);
  // toda mudança reordena por página e tira o mostrarSe que deixou de valer
  const mudar = (novas: Pergunta[]) => aoMudar(consertar(emOrdem(novas)));
  const grupos = porPagina(perguntas);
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
      {grupos.map((g) => (
        <PaginaDoEditor
          key={g.pagina}
          grupo={g}
          comTitulo={grupos.length > 1}
          perguntas={perguntas}
          campos={campos.data ?? []}
          erro={erro}
          aoMudar={mudar}
        />
      ))}
      {perguntas.length < MAXIMO && (
        <Acrescentar
          aoAcrescentar={(tipo) =>
            mudar([...perguntas, novaPergunta(tipo, perguntas, ultimaPagina(perguntas))])
          }
        />
      )}
    </div>
  );
}

interface PaginaProps {
  grupo: GrupoDaPagina;
  comTitulo: boolean;
  perguntas: Pergunta[];
  campos: readonly CampoEmVigor[];
  erro: ErroLocalizado | undefined;
  aoMudar: (perguntas: Pergunta[]) => void;
}

function PaginaDoEditor({ grupo, comTitulo, perguntas, campos, erro, aoMudar }: PaginaProps) {
  const trocar = (i: number, p: Pergunta) => aoMudar(perguntas.map((x, j) => (j === i ? p : x)));
  const rotulo = `Página ${grupo.pagina + 1}`;
  return (
    <section aria-label={rotulo} className="flex flex-col gap-2">
      {comTitulo && <h3 className="text-sm font-medium">{rotulo}</h3>}
      <ol className="flex flex-col gap-3">
        {grupo.itens.map(({ pergunta: p, indice: i }) => (
          <EditorDaPergunta
            key={p.id}
            pergunta={p}
            indice={i}
            perguntas={perguntas}
            campos={campos}
            erro={erro?.pergunta === i ? erro.texto : undefined}
            aoMudar={(nova) => trocar(i, nova)}
            aoMover={(passo) => aoMudar(moverNaPagina(perguntas, i, passo))}
            aoTirar={() => aoMudar(perguntas.filter((_, j) => j !== i))}
          />
        ))}
      </ol>
    </section>
  );
}

function Acrescentar({ aoAcrescentar }: { aoAcrescentar: (tipo: TipoPergunta) => void }) {
  const [tipo, setTipo] = useState<TipoPergunta>("texto_curto");
  return (
    <div className="flex flex-col gap-2 border-t pt-3">
      <div className="flex flex-wrap items-end gap-2">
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
      <p className="text-[13px] text-muted-foreground">
        A pergunta nova entra na última página. Para abrir outra página, troque a página de uma
        pergunta.
      </p>
    </div>
  );
}
