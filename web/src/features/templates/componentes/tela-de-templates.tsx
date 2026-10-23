import { useState } from "react";

import type { Template } from "@/api/tipos";
import { Button } from "@/ui/button";
import { Carregando, EstadoErro, EstadoVazio, Esqueleto } from "@/ui/estado";

import { useTemplates } from "../api/templates";
import { FormularioDeTemplate } from "./formulario-de-template";
import { COLUNAS, LinhaDoTemplate } from "./linha-do-template";

export function TelaDeTemplates({ admin }: { admin: boolean }) {
  const consulta = useTemplates();
  const [criando, setCriando] = useState(false);
  return (
    <main className="max-w-5xl space-y-6 p-4 md:px-10 md:py-8">
      <div className="flex flex-wrap items-baseline justify-between gap-2">
        <h1 className="text-lg font-semibold">Templates do WhatsApp</h1>
        {admin && !criando && <Button onClick={() => setCriando(true)}>Novo template</Button>}
      </div>
      {criando && <FormularioDeTemplate aoFechar={() => setCriando(false)} />}
      {consulta.isPending ? (
        <Carregando rotulo="Lendo os templates">
          <Esqueleto className="h-40 w-full" />
        </Carregando>
      ) : consulta.isError ? (
        <EstadoErro
          mensagem="Não foi possível ler os templates da Meta."
          aoTentar={() => void consulta.refetch()}
        />
      ) : consulta.data.length === 0 ? (
        <EstadoVazio titulo="Nenhum template nesta conta">
          {admin
            ? "Crie o primeiro para falar com o cliente depois das 24 h."
            : "Peça a um admin para criar o primeiro."}
        </EstadoVazio>
      ) : (
        <Tabela templates={consulta.data} admin={admin} />
      )}
    </main>
  );
}

function Tabela({ templates, admin }: { templates: Template[]; admin: boolean }) {
  return (
    <div className="divide-y border-y">
      <div
        aria-hidden
        className={`${COLUNAS} hidden py-2 text-xs font-medium text-muted-foreground md:grid`}
      >
        <span>Nome</span>
        <span>Idioma</span>
        <span>Categoria</span>
        <span>Situação</span>
        <span>Motivo da recusa</span>
        <span />
      </div>
      <ul className="divide-y">
        {templates.map((t) => (
          <LinhaDoTemplate key={t.id} template={t} admin={admin} />
        ))}
      </ul>
    </div>
  );
}
