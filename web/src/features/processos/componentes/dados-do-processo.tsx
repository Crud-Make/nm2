import { useState, type FormEvent } from "react";

import { Button } from "@/ui/button";

import { useEditar } from "../api/processos";
import { rotuloDaSituacao } from "../formatacao";
import type { Processo } from "../tipos";
import { CamposDoProcesso, useCamposDoProcesso } from "./campos-do-processo";
import { AcoesDoFormulario, ErroDoFormulario } from "./formulario";

export function DadosDoProcesso({ processo }: { processo: Processo }) {
  const [editando, setEditando] = useState(false);
  if (editando) return <Edicao processo={processo} aoFechar={() => setEditando(false)} />;
  return (
    <section aria-label="Dados do processo" className="space-y-2">
      <div className="flex items-center justify-between gap-2">
        <h3 className="text-sm font-semibold">Dados</h3>
        <Button variante="contorno" className="h-8" onClick={() => setEditando(true)}>
          Editar dados
        </Button>
      </div>
      <dl className="grid gap-x-6 gap-y-1 text-sm sm:grid-cols-[auto_1fr]">
        <dt className="text-muted-foreground">Área</dt>
        <dd>{processo.area ?? "não informada"}</dd>
        <dt className="text-muted-foreground">Parte contrária</dt>
        <dd>{processo.parteContraria ?? "não informada"}</dd>
        <dt className="text-muted-foreground">Situação</dt>
        <dd>{rotuloDaSituacao(processo.situacao)}</dd>
        <dt className="text-muted-foreground">Segredo de justiça</dt>
        <dd>{processo.segredoJustica ? "Sim: o andamento não é contado ao cliente" : "Não"}</dd>
      </dl>
    </section>
  );
}

function Edicao({ processo, aoFechar }: { processo: Processo; aoFechar: () => void }) {
  const campos = useCamposDoProcesso(processo);
  const editar = useEditar(processo.id);
  function salvar(evento: FormEvent) {
    evento.preventDefault();
    // PATCH: campo vazio vai como texto vazio para apagar o que havia
    editar.mutate(
      {
        ...campos.corpo,
        area: campos.valores.area.trim(),
        parteContraria: campos.valores.parteContraria.trim(),
      },
      { onSuccess: aoFechar },
    );
  }
  return (
    <form onSubmit={salvar} aria-label="Editar dados do processo" className="space-y-3">
      <h3 className="text-sm font-semibold">Dados</h3>
      <CamposDoProcesso campos={campos} />
      <ErroDoFormulario
        erro={editar.error}
        padrao="Não foi possível salvar os dados. Tente de novo."
      />
      <AcoesDoFormulario rotulo="Salvar dados" salvando={editar.isPending} aoCancelar={aoFechar} />
    </form>
  );
}
