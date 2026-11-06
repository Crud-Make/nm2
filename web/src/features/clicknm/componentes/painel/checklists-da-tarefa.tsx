import { useChecklists } from "../../api/checklists";
import type { Checklist, TarefaCompleta } from "../../api/tipos";
import { arvoreDoChecklist } from "../../checklist";
import { ErroPerto, mensagemDoErro } from "../erro-perto";
import { CampoDeTexto } from "./campo-de-texto";
import { ItensDoChecklist } from "./item-do-checklist";

type Escritas = ReturnType<typeof useChecklists>;

export function ChecklistsDaTarefa({ tarefa }: { tarefa: TarefaCompleta }) {
  const escritas = useChecklists();
  const erro = Object.values(escritas).find((m) => m.isError)?.error ?? null;
  return (
    <section aria-label="Checklists" className="flex flex-col gap-3">
      <h3 className="text-xs font-semibold text-texto-2">Checklists</h3>
      {tarefa.checklists.map((c) => (
        <BlocoDoChecklist key={c.id} checklist={c} escritas={escritas} />
      ))}
      <ErroPerto texto={mensagemDoErro(erro)} />
      <CampoDeTexto
        rotulo="Nome do checklist"
        acao="Criar checklist"
        max={200}
        aoEnviar={(nome, fim) =>
          escritas.criarChecklist.mutate({ tarefaId: tarefa.id, nome }, { onSuccess: fim })
        }
      />
    </section>
  );
}

function BlocoDoChecklist({ checklist, escritas }: { checklist: Checklist; escritas: Escritas }) {
  const ramos = arvoreDoChecklist(checklist.itens);
  const feitos = checklist.itens.filter((i) => i.feito).length;
  return (
    <div aria-label={checklist.nome} role="group" className="flex flex-col gap-1">
      <div className="flex items-center gap-2 text-[13px] font-medium">
        <span className="min-w-0 flex-1 truncate">{checklist.nome}</span>
        <span className="text-xs font-normal text-muted-foreground tabular-nums">
          {feitos}/{checklist.itens.length}
        </span>
        <button
          type="button"
          className="text-xs font-normal text-muted-foreground hover:text-foreground"
          onClick={() => escritas.apagarChecklist.mutate(checklist.id)}
        >
          Apagar checklist
        </button>
      </div>
      <ItensDoChecklist ramos={ramos} escritas={escritas} />
      <CampoDeTexto
        rotulo={`Novo item em ${checklist.nome}`}
        acao="Adicionar item"
        max={500}
        aoEnviar={(texto, fim) =>
          escritas.criarItem.mutate(
            { checklistId: checklist.id, corpo: { texto } },
            { onSuccess: fim },
          )
        }
      />
    </div>
  );
}
