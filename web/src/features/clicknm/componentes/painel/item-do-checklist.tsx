import { cn } from "cn";
import { useState } from "react";

import { useEquipe } from "../../api/arvore";
import type { EdicaoDoItem, useChecklists } from "../../api/checklists";
import type { ItemChecklist } from "../../api/tipos";
import type { RamoDoChecklist } from "../../checklist";
import { posicaoAoSoltar } from "../../regras";
import { CampoDeTexto } from "./campo-de-texto";

type Escritas = ReturnType<typeof useChecklists>;

interface Arrastando {
  id: string;
  irmaos: readonly string[];
}

interface Props {
  ramos: RamoDoChecklist[];
  escritas: Escritas;
}

// arrastar só entre irmãos (mesmo nível e mesmo pai), como a árvore da A1
function useArraste(escritas: Escritas) {
  const [arrastando, setArrastando] = useState<Arrastando>();
  const soltar = (alvoId: string) => {
    if (arrastando === undefined) return;
    const mudanca = posicaoAoSoltar(arrastando.irmaos, arrastando.id, alvoId);
    setArrastando(undefined);
    if (mudanca !== undefined)
      escritas.editarItem.mutate({ id: arrastando.id, corpo: { posicao: mudanca.posicao } });
  };
  return { arrastando, aoArrastar: setArrastando, aoSoltar: soltar };
}

export function ItensDoChecklist({ ramos, escritas }: Props) {
  const arraste = useArraste(escritas);
  const raiz = ramos.map((r) => r.item.id);
  if (ramos.length === 0) return <p className="text-[13px] text-muted-foreground">Sem itens.</p>;
  return (
    <ul className="flex flex-col">
      {ramos.map((ramo, i) => (
        <li key={ramo.item.id}>
          <LinhaDoItem
            item={ramo.item}
            irmaos={raiz}
            anteriorId={ramos[i - 1]?.item.id}
            temFilhos={ramo.filhos.length > 0}
            escritas={escritas}
            {...arraste}
          />
          <ul className="ml-6 flex flex-col">
            {ramo.filhos.map((f) => (
              <li key={f.id}>
                <LinhaDoItem
                  item={f}
                  irmaos={ramo.filhos.map((x) => x.id)}
                  escritas={escritas}
                  {...arraste}
                />
              </li>
            ))}
          </ul>
        </li>
      ))}
    </ul>
  );
}

interface LinhaProps {
  item: ItemChecklist;
  irmaos: readonly string[];
  anteriorId?: string;
  temFilhos?: boolean;
  escritas: Escritas;
  arrastando: Arrastando | undefined;
  aoArrastar: (a: Arrastando | undefined) => void;
  aoSoltar: (alvoId: string) => void;
}

function LinhaDoItem(p: LinhaProps) {
  const { item, escritas } = p;
  const [subitem, setSubitem] = useState(false);
  const editar = (corpo: EdicaoDoItem) => escritas.editarItem.mutate({ id: item.id, corpo });
  const doMesmoGrupo = p.arrastando?.irmaos.includes(item.id) ?? false;
  return (
    <>
      <div
        draggable
        onDragStart={() => p.aoArrastar({ id: item.id, irmaos: p.irmaos })}
        onDragOver={(e) => doMesmoGrupo && e.preventDefault()}
        onDrop={() => p.aoSoltar(item.id)}
        onDragEnd={() => p.aoArrastar(undefined)}
        className="group flex min-h-8 items-center gap-2 text-[13px]"
      >
        <input
          type="checkbox"
          aria-label={`Feito: ${item.texto}`}
          checked={item.feito}
          onChange={(e) => editar({ feito: e.target.checked })}
        />
        <span className={cn("min-w-0 flex-1", item.feito && "text-muted-foreground line-through")}>
          {item.texto}
        </span>
        <ResponsavelDoItem item={item} aoMudar={(responsavelId) => editar({ responsavelId })} />
        <AcoesDoItem {...p} aoSubitem={() => setSubitem((s) => !s)} aoEditar={editar} />
      </div>
      {subitem && <NovoSubitem item={item} escritas={escritas} />}
    </>
  );
}

function NovoSubitem({ item, escritas }: { item: ItemChecklist; escritas: Escritas }) {
  return (
    <div className="ml-6">
      <CampoDeTexto
        rotulo={`Subitem de ${item.texto}`}
        acao="Adicionar subitem"
        max={500}
        aoEnviar={(texto, fim) =>
          escritas.criarItem.mutate(
            { checklistId: item.checklistId, corpo: { texto, paiId: item.id } },
            { onSuccess: fim },
          )
        }
      />
    </div>
  );
}

function ResponsavelDoItem(p: { item: ItemChecklist; aoMudar: (id: string | null) => void }) {
  const equipe = useEquipe();
  return (
    <select
      aria-label={`Responsável por ${p.item.texto}`}
      value={p.item.responsavel?.id ?? ""}
      onChange={(e) => p.aoMudar(e.target.value === "" ? null : e.target.value)}
      className="h-7 w-28 rounded-md bg-card text-xs text-texto-2"
    >
      <option value="">Sem responsável</option>
      {(equipe.data ?? []).map((pessoa) => (
        <option key={pessoa.id} value={pessoa.id}>
          {pessoa.nome}
        </option>
      ))}
    </select>
  );
}

type Acoes = LinhaProps & {
  aoSubitem: () => void;
  aoEditar: (corpo: { paiId: string | null }) => void;
};

function AcoesDoItem({ item, anteriorId, temFilhos, escritas, aoSubitem, aoEditar }: Acoes) {
  const nivel = item.paiId === undefined ? 0 : 1;
  const botao = "h-7 px-1 text-xs text-muted-foreground hover:text-foreground";
  return (
    <span className="flex gap-1">
      {nivel === 0 && (
        <button type="button" className={botao} onClick={aoSubitem}>
          Subitem
        </button>
      )}
      {nivel === 0 && anteriorId !== undefined && !temFilhos && (
        <button type="button" className={botao} onClick={() => aoEditar({ paiId: anteriorId })}>
          Pôr no de cima
        </button>
      )}
      {nivel === 1 && (
        <button type="button" className={botao} onClick={() => aoEditar({ paiId: null })}>
          Tirar do item
        </button>
      )}
      <button
        type="button"
        aria-label={`Apagar ${item.texto}`}
        className={botao}
        onClick={() => escritas.apagarItem.mutate(item.id)}
      >
        Apagar
      </button>
    </span>
  );
}
