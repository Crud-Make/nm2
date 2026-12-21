import { useState, type ReactNode } from "react";

import { AuditoriaDePasta } from "./auditoria-drive";
import { ConsultasDoCaco } from "./consultas-do-caco";
import { PastasDoCaco } from "./pastas-do-caco";
import { RaioXDaTarefa } from "./raio-x-da-tarefa";
import { ValidacaoDoAcervo } from "./validacao-do-acervo";

// spec 089: só admin e só com o Drive conectado; cada seção abre quando clicada e só então lê a API
// spec 091: validação dos fragmentos e conferência por ID, lidas direto do PostgreSQL
// spec 094: o histórico do ClickUp vem de outra feature, montado pela rota
export function AcervoDoDrive({ historico }: { historico?: ReactNode }) {
  return (
    <div className="mt-3 divide-y border-t">
      <Secao titulo="Auditoria de pasta">
        <AuditoriaDePasta />
      </Secao>
      <Secao titulo="Validação dos fragmentos">
        <ValidacaoDoAcervo />
      </Secao>
      <Secao titulo="Conferir tarefa por ID">
        <RaioXDaTarefa />
      </Secao>
      <Secao titulo="Pastas que o Caco lê">
        <PastasDoCaco />
      </Secao>
      <Secao titulo="Consultas do Caco">
        <ConsultasDoCaco />
      </Secao>
      {historico !== undefined && <Secao titulo="Histórico do ClickUp">{historico}</Secao>}
    </div>
  );
}

// spec 094, Fase 2: a carga do histórico é por arquivo enviado, não pelo Drive; sem Drive conectado, só essa seção
export function HistoricoSemDrive({ historico }: { historico?: ReactNode }) {
  if (historico === undefined) return null;
  return (
    <div className="mt-3 divide-y border-t">
      <Secao titulo="Histórico do ClickUp">{historico}</Secao>
    </div>
  );
}

function Secao({ titulo, children }: { titulo: string; children: ReactNode }) {
  const [vista, setVista] = useState(false); // depois de aberta fica montada: fechar não perde a auditoria
  return (
    <details className="py-2" onToggle={(e) => e.currentTarget.open && setVista(true)}>
      <summary className="cursor-pointer text-sm font-semibold text-[#001b7f] select-none dark:text-[#349dff]">
        {titulo}
      </summary>
      {vista && <div className="pt-3 pb-1">{children}</div>}
    </details>
  );
}
