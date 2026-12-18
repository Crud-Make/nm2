import { useState, type ReactNode } from "react";

import { AuditoriaDePasta } from "./auditoria-drive";
import { ConsultasDoCaco } from "./consultas-do-caco";
import { PastasDoCaco } from "./pastas-do-caco";

// spec 089: só admin e só com o Drive conectado; cada seção abre quando clicada e só então lê a API
export function AcervoDoDrive() {
  return (
    <div className="mt-3 divide-y border-t">
      <Secao titulo="Auditoria de pasta">
        <AuditoriaDePasta />
      </Secao>
      <Secao titulo="Pastas que o Caco lê">
        <PastasDoCaco />
      </Secao>
      <Secao titulo="Consultas do Caco">
        <ConsultasDoCaco />
      </Secao>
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
