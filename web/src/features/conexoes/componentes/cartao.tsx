import type { ReactNode } from "react";

import { dataEHora, NOMES, type Conexao } from "../formatacao";
import { ConectarOutlook } from "./conectar-outlook";
import { Selo } from "./selo";
import { TrocaDeToken } from "./troca-de-token";

interface Props {
  conexao: Conexao;
  admin: boolean;
  aberto: boolean;
  aoAlternar: (abrir: boolean) => void;
  conteudo: ReactNode;
}

export function Cartao({ conexao, admin, aberto, aoAlternar, conteudo }: Props) {
  const { tipo, situacao, conta, ultimaEm, venceEm } = conexao;
  const expansivel = tipo === "outlook" || (tipo === "google_agenda" && admin);
  const nome = NOMES[tipo];
  return (
    <section aria-label={nome} className="space-y-3 rounded-2xl bg-card p-5 shadow-flutuante">
      <header className="flex flex-wrap items-center gap-3">
        <h2 className="font-semibold">{nome}</h2>
        <Selo situacao={situacao} />
        <p className="text-sm text-muted-foreground">{conta ?? "Sem conta ligada"}</p>
        <p className="text-sm text-muted-foreground md:ml-auto">
          {ultimaEm === undefined ? "Nada recebido ainda" : `Última em ${dataEHora(ultimaEm)}`}
        </p>
      </header>
      {venceEm !== undefined && situacao === "vence_logo" && (
        <p className="text-sm text-atencao">Vence em {dataEHora(venceEm)}. Troque o token.</p>
      )}
      {admin && (tipo === "whatsapp" || tipo === "instagram") && (
        <TrocaDeToken canal={tipo} nome={nome} />
      )}
      {admin && tipo === "outlook" && situacao !== "conectado" && <ConectarOutlook />}
      {expansivel && (
        <button
          type="button"
          aria-expanded={aberto}
          onClick={() => aoAlternar(!aberto)}
          className="text-sm underline focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none"
        >
          {aberto ? "Fechar" : tipo === "outlook" ? "Ver movimentações" : "Abrir agenda"}
        </button>
      )}
      {expansivel && aberto && <div className="border-t pt-3">{conteudo}</div>}
    </section>
  );
}
