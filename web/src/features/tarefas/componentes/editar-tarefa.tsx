import { useState, type FormEvent } from "react";

import { Button } from "@/ui/button";
import { Input } from "@/ui/input";

import { useEditarTarefa } from "../api/tarefas";
import { prazoParaLocal, type Tarefa } from "../rotulos";
import { Campo, TEXTO } from "./campo";
import { erroDaApi, lerEdicao } from "./envio";
import { SeletorDePrioridade, SeletorDeResponsavel } from "./seletores";

function Campos(p: { tarefa: Tarefa; msg: (campo: string) => string | undefined }) {
  const id = (nome: string) => `${nome}-${p.tarefa.id}`;
  return (
    <>
      <Campo id={id("descricao")} rotulo="Descrição" erro={p.msg("descricao")}>
        <textarea
          id={id("descricao")}
          name="descricao"
          className={TEXTO}
          defaultValue={p.tarefa.descricao}
          aria-invalid={p.msg("descricao") !== undefined}
        />
      </Campo>
      <div className="grid gap-3 sm:grid-cols-3">
        <Campo id={id("responsavel")} rotulo="Responsável" erro={p.msg("responsavel")}>
          <SeletorDeResponsavel
            id={id("responsavel")}
            inicial={p.tarefa.responsavel?.id}
            erro={p.msg("responsavel")}
          />
        </Campo>
        <Campo id={id("prioridade")} rotulo="Prioridade" erro={p.msg("prioridade")}>
          <SeletorDePrioridade id={id("prioridade")} inicial={p.tarefa.prioridade} />
        </Campo>
        <Campo id={id("prazo")} rotulo="Prazo" erro={p.msg("prazo")}>
          <Input
            id={id("prazo")}
            name="prazo"
            type="datetime-local"
            defaultValue={p.tarefa.prazo === undefined ? "" : prazoParaLocal(p.tarefa.prazo)}
          />
        </Campo>
      </div>
    </>
  );
}

export function EditarTarefa(p: { tarefa: Tarefa; aoFechar: () => void }) {
  const editar = useEditarTarefa();
  const [erro, setErro] = useState<ReturnType<typeof erroDaApi>>();
  const msg = (campo: string) => (erro?.campo === campo ? erro.mensagem : undefined);
  const salvar = (evento: FormEvent<HTMLFormElement>) => {
    evento.preventDefault();
    const edicao = lerEdicao(new FormData(evento.currentTarget));
    if ("campo" in edicao) return setErro(edicao);
    setErro(undefined);
    editar.mutate(
      { id: p.tarefa.id, edicao },
      { onSuccess: p.aoFechar, onError: (falha) => setErro(erroDaApi(falha)) },
    );
  };
  return (
    <form onSubmit={salvar} className="space-y-3 border-t pt-2">
      <Campos tarefa={p.tarefa} msg={msg} />
      {msg("geral") !== undefined && <p className="text-xs text-destructive">{msg("geral")}</p>}
      <div className="flex justify-end gap-2">
        <Button variante="contorno" className="h-8" onClick={p.aoFechar}>
          Cancelar
        </Button>
        <Button type="submit" className="h-8" disabled={editar.isPending}>
          {editar.isPending ? "Salvando..." : "Salvar"}
        </Button>
      </div>
    </form>
  );
}
