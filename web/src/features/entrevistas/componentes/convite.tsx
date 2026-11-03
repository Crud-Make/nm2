import { useState } from "react";

import type { components } from "@/api/esquema";
import { Button } from "@/ui/button";

import { useConvidar, useTemplatesAprovados } from "../api/entrevistas";
import { dataPorExtenso } from "../formatacao";
import { mensagemDaAcao } from "../mensagens";
import type { Entrevista } from "../rotulos";

type Template = components["schemas"]["Template"];

const SEM_TEMPLATE =
  "Nenhum template aprovado. Crie em Templates um com três variáveis (nome, data e link) e espere a Meta aprovar.";

export function Convite({ entrevista }: { entrevista: Entrevista }) {
  const convite = entrevista.convite;
  if (convite === undefined) return <Enviar id={entrevista.id} />;
  if (convite.situacao === "enviado") {
    const quando =
      convite.enviadoEm === undefined ? "" : ` em ${dataPorExtenso(convite.enviadoEm)}`;
    return <p className="text-sm">Convite enviado{quando}.</p>;
  }
  if (convite.situacao === "na_fila") {
    return <p className="text-sm text-muted-foreground">Convite na fila de envio.</p>;
  }
  return (
    <div className="space-y-2">
      <p role="status" className="text-sm text-destructive">
        O convite falhou{convite.motivo === undefined ? "." : `: ${convite.motivo}.`} As tentativas
        automáticas acabaram.
      </p>
      <Enviar id={entrevista.id} acao="Tentar de novo" />
    </div>
  );
}

function Enviar({ id, acao = "Enviar convite" }: { id: string; acao?: string }) {
  const templates = useTemplatesAprovados();
  if (templates.isPending) {
    return <p className="text-sm text-muted-foreground">Carregando os templates...</p>;
  }
  if (templates.isError) {
    return (
      <p role="alert" className="text-sm text-destructive">
        Não foi possível listar os templates.{" "}
        <button type="button" className="underline" onClick={() => void templates.refetch()}>
          Tentar de novo
        </button>
      </p>
    );
  }
  if (templates.data.length === 0) return <p className="text-sm">{SEM_TEMPLATE}</p>;
  return <Escolher id={id} acao={acao} templates={templates.data} />;
}

function Escolher(p: { id: string; acao: string; templates: Template[] }) {
  const { id, templates } = p;
  const convidar = useConvidar(id);
  const [escolhido, setEscolhido] = useState("");
  const nome = escolhido === "" ? (templates[0]?.nome ?? "") : escolhido;
  return (
    <div className="flex flex-wrap items-end gap-2">
      <label className="block min-w-0 flex-1 space-y-1.5">
        <span className="text-xs text-muted-foreground">Template do convite</span>
        <select
          value={nome}
          onChange={(e) => setEscolhido(e.target.value)}
          className="h-9 w-full rounded-lg border border-input bg-card px-2 text-sm"
        >
          {templates.map((t) => (
            <option key={t.id} value={t.nome}>
              {t.nome} ({t.idioma})
            </option>
          ))}
        </select>
      </label>
      <Button disabled={convidar.isPending} onClick={() => convidar.mutate(nome)}>
        {convidar.isPending ? "Enviando..." : p.acao}
      </Button>
      {convidar.isError && (
        <p role="alert" className="w-full text-sm text-destructive">
          {mensagemDaAcao(convidar.error, "Não foi possível enviar o convite. Tente de novo.")}
        </p>
      )}
    </div>
  );
}
