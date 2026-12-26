import { useState, type ReactNode } from "react";

import { Button } from "@/ui/button";

import { dataEHora, NOMES, type Conexao } from "../formatacao";
import { ConectarNumero } from "./conectar-numero";
import { ConectarOutlook } from "./conectar-outlook";
import { Selo } from "./selo";
import { TrocaDeToken } from "./troca-de-token";

// botão de linha: 28 px, como nas listas densas
export const COMPACTO = "h-7 px-2.5 text-xs";

export const COLUNAS =
  "grid gap-x-4 gap-y-1 md:grid-cols-[minmax(0,9rem)_minmax(0,1fr)_8rem_minmax(0,9rem)_minmax(10rem,auto)] md:items-center";

interface Props {
  conexao: Conexao;
  admin: boolean;
  aberto: boolean;
  aoAlternar: (abrir: boolean) => void;
  conteudo: ReactNode;
}

type Painel = "token" | "numero" | "outlook" | undefined;

// uma linha da tabela de Conexões; o que a ação abre ocupa a largura toda, embaixo
export function Cartao({ conexao, admin, aberto, aoAlternar, conteudo }: Props) {
  const { tipo, situacao, conta, ultimaEm, venceEm } = conexao;
  const [painel, setPainel] = useState<Painel>();
  const nome = NOMES[tipo];
  return (
    <section aria-label={nome} className="py-2">
      <div className={COLUNAS}>
        <h2 className="text-[13px] font-semibold">{nome}</h2>
        <p className="truncate text-sm text-muted-foreground tabular-nums">
          {conta ?? "Sem conta ligada"}
        </p>
        <Selo situacao={situacao} />
        <p className="text-sm text-muted-foreground tabular-nums">
          {ultimaEm === undefined ? "—" : dataEHora(ultimaEm)}
        </p>
        <div className="mt-2 md:mt-0 md:justify-self-end">
          <Acao
            conexao={conexao}
            admin={admin}
            aberto={aberto}
            painel={painel}
            aoPainel={setPainel}
            aoAlternar={aoAlternar}
          />
        </div>
      </div>
      {venceEm !== undefined && situacao === "vence_logo" && (
        <p className="mt-1 text-xs text-atencao">
          O token vence em {dataEHora(venceEm)}. Troque antes para o Instagram não parar.
        </p>
      )}
      <PainelAberto conexao={conexao} painel={painel} aoFechar={() => setPainel(undefined)} />
      {aberto && <div className="mt-2 border-t pt-3">{conteudo}</div>}
    </section>
  );
}

interface PropsDoPainel {
  conexao: Conexao;
  painel: Painel;
  aoFechar: () => void;
}

function PainelAberto({ conexao, painel, aoFechar }: PropsDoPainel) {
  const { tipo } = conexao;
  if (painel === "token" && (tipo === "whatsapp" || tipo === "instagram")) {
    return (
      <div className="mt-4 max-w-md">
        <TrocaDeToken canal={tipo} nome={NOMES[tipo]} aoFechar={aoFechar} />
      </div>
    );
  }
  if (painel === "numero") {
    return (
      <div className="mt-4 max-w-md">
        <ConectarNumero aoFechar={aoFechar} />
      </div>
    );
  }
  if (painel === "outlook") {
    return (
      <div className="mt-4">
        <ConectarOutlook />
      </div>
    );
  }
  return null;
}

interface PropsDaAcao {
  conexao: Conexao;
  admin: boolean;
  aberto: boolean;
  painel: Painel;
  aoPainel: (painel: Painel) => void;
  aoAlternar: (abrir: boolean) => void;
}

function Acao({ conexao, admin, aberto, painel, aoPainel, aoAlternar }: PropsDaAcao) {
  const { tipo, situacao } = conexao;
  if ((tipo === "whatsapp" || tipo === "instagram") && admin) {
    if (painel !== undefined) return null;
    return (
      <div className="flex items-center gap-2">
        {tipo === "whatsapp" && <LinkDosTemplates />}
        {tipo === "whatsapp" && (
          <Button variante="contorno" className={COMPACTO} onClick={() => aoPainel("numero")}>
            Conectar número
          </Button>
        )}
        <Button variante="contorno" className={COMPACTO} onClick={() => aoPainel("token")}>
          Trocar token
        </Button>
      </div>
    );
  }
  if (tipo === "whatsapp") return <LinkDosTemplates />;
  if (tipo === "outlook" && admin && situacao !== "conectado" && painel !== "outlook") {
    return (
      <Button variante="contorno" className={COMPACTO} onClick={() => aoPainel("outlook")}>
        Conectar Outlook
      </Button>
    );
  }
  if (tipo === "outlook" || (tipo === "google_agenda" && admin)) {
    const rotulo = tipo === "outlook" ? "Ver movimentações" : "Abrir agenda";
    return (
      <Button variante="contorno" className={COMPACTO} aria-expanded={aberto} onClick={() => aoAlternar(!aberto)}>
        {aberto ? "Fechar" : rotulo}
      </Button>
    );
  }
  return null;
}

function LinkDosTemplates() {
  return (
    <a href="/templates" className="text-xs font-medium text-canal-acento hover:underline">
      Templates
    </a>
  );
}
