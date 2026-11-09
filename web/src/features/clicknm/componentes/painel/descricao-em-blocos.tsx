import { cn } from "cn";
import { useState } from "react";

import { Button } from "@/ui/button";

import { useEditarTarefa } from "../../api/ficha";
import type { Bloco, TarefaCompleta } from "../../api/tipos";
import {
  ROTULO_DO_BLOCO,
  blocoDepois,
  blocosParaGravar,
  mudarBloco,
  novoBloco,
  problemaDaDescricao,
  type TipoDeBloco,
} from "../../descricao";
import { ErroPerto, mensagemDoErro } from "../erro-perto";

const ESTILO: Record<TipoDeBloco, string> = {
  paragrafo: "text-[13px]",
  titulo: "text-[15px] font-semibold",
  lista: "text-[13px] pl-4",
  lista_numerada: "text-[13px] pl-4",
  citacao: "text-[13px] border-l-2 pl-3 text-texto-2",
  codigo: "font-mono text-xs bg-muted",
};

const MARCA: Partial<Record<TipoDeBloco, string>> = { lista: "•", lista_numerada: "1." };

function ehTipo(v: string): v is TipoDeBloco {
  return v in ROTULO_DO_BLOCO;
}

function iniciais(tarefa: TarefaCompleta): Bloco[] {
  const blocos = tarefa.descricaoRica?.blocos ?? [];
  return blocos.length > 0 ? blocos : [novoBloco()];
}

// editor por blocos, sem biblioteca: cada bloco tem um tipo e um texto (spec 055-B)
export function DescricaoEmBlocos({ tarefa }: { tarefa: TarefaCompleta }) {
  const [blocos, setBlocos] = useState(() => iniciais(tarefa));
  const editar = useEditarTarefa(tarefa.id);
  const paraGravar = blocosParaGravar(blocos);
  const problema = problemaDaDescricao(paraGravar);
  const mudou = JSON.stringify(paraGravar) !== JSON.stringify(tarefa.descricaoRica?.blocos ?? []);
  const gravar = () =>
    editar.mutate({ descricaoRica: paraGravar.length === 0 ? null : { blocos: paraGravar } });
  return (
    <section aria-label="Descrição" className="flex flex-col gap-2">
      <h3 className="text-xs font-semibold text-texto-2">Descrição</h3>
      <ol className="flex flex-col gap-1">
        {blocos.map((b) => (
          <LinhaDoBloco
            key={b.id}
            bloco={b}
            sozinho={blocos.length === 1}
            aoMudar={(parte) => setBlocos((bs) => mudarBloco(bs, b.id, parte))}
            aoAbaixo={() => setBlocos((bs) => blocoDepois(bs, b.id, novoBloco(b.tipo)))}
            aoTirar={() => setBlocos((bs) => bs.filter((x) => x.id !== b.id))}
          />
        ))}
      </ol>
      <ErroPerto texto={problema ?? mensagemDoErro(editar.error)} />
      {mudou && (
        <Button
          className="h-8 self-start"
          disabled={problema !== undefined || editar.isPending}
          onClick={gravar}
        >
          Gravar descrição
        </Button>
      )}
    </section>
  );
}

interface LinhaProps {
  bloco: Bloco;
  sozinho: boolean;
  aoMudar: (parte: Partial<Bloco>) => void;
  aoAbaixo: () => void;
  aoTirar: () => void;
}

function LinhaDoBloco({ bloco, sozinho, aoMudar, aoAbaixo, aoTirar }: LinhaProps) {
  const rotulo = ROTULO_DO_BLOCO[bloco.tipo];
  return (
    <li className="group flex items-start gap-1">
      <TipoDoBloco bloco={bloco} aoMudar={aoMudar} />
      <span aria-hidden className="w-4 pt-1 text-xs text-muted-foreground">
        {MARCA[bloco.tipo]}
      </span>
      <textarea
        aria-label={`Texto do bloco (${rotulo})`}
        value={bloco.texto}
        maxLength={10000}
        rows={Math.max(1, bloco.texto.split("\n").length)}
        placeholder={sozinho ? "Escreva a descrição da tarefa" : undefined}
        onChange={(e) => aoMudar({ texto: e.target.value })}
        className={cn(
          "min-w-0 flex-1 resize-none rounded-md px-1 py-1 hover:bg-pairar focus-visible:ring-2 focus-visible:ring-ring/30 focus-visible:outline-none",
          ESTILO[bloco.tipo],
        )}
      />
      <span className="flex gap-1 text-xs text-muted-foreground">
        <button type="button" className="h-7 px-1 hover:text-foreground" onClick={aoAbaixo}>
          Bloco abaixo
        </button>
        {!sozinho && (
          <button type="button" className="h-7 px-1 hover:text-foreground" onClick={aoTirar}>
            Tirar
          </button>
        )}
      </span>
    </li>
  );
}

function TipoDoBloco({
  bloco,
  aoMudar,
}: {
  bloco: Bloco;
  aoMudar: (parte: Partial<Bloco>) => void;
}) {
  return (
    <select
      aria-label={`Tipo do bloco (${ROTULO_DO_BLOCO[bloco.tipo]})`}
      value={bloco.tipo}
      onChange={(e) => ehTipo(e.target.value) && aoMudar({ tipo: e.target.value })}
      className="h-7 w-24 shrink-0 rounded-md bg-card text-xs text-muted-foreground"
    >
      {Object.entries(ROTULO_DO_BLOCO).map(([v, nome]) => (
        <option key={v} value={v}>
          {nome}
        </option>
      ))}
    </select>
  );
}
