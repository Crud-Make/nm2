import { useState, type ReactNode } from "react";

import type { components } from "@/api/esquema";
import { Button } from "@/ui/button";
import { Carregando, EstadoErro, EstadoVazio, Esqueleto } from "@/ui/estado";

import { useConexoesDoEscritorio, useSouAdmin } from "../../api/conectores";
import {
  useConectarGoogle,
  useDesconectarGoogle,
  useServicoGoogle,
  type ServicoGoogle,
} from "../../api/google";

type Conexao = components["schemas"]["Conexao"];

const NOMES: Record<Conexao["tipo"], string> = {
  whatsapp: "WhatsApp",
  instagram: "Instagram",
  outlook: "E-mail Outlook",
  google_agenda: "Google Agenda",
};

const SITUACOES: Record<Conexao["situacao"], string> = {
  conectado: "Conectada",
  nao_conectado: "Desconectada",
  caiu: "Precisa reconectar",
  vence_logo: "Vence logo: reconecte",
};

function Linha(p: {
  nome: string;
  conta?: string;
  situacao: string;
  atencao: boolean;
  acao?: ReactNode;
}) {
  return (
    <li className="flex flex-wrap items-center justify-between gap-2 py-3">
      <div className="min-w-0">
        <p className="text-sm font-medium">{p.nome}</p>
        <p
          className={`text-xs ${p.atencao ? "font-medium text-atencao" : "text-muted-foreground"}`}
        >
          {p.situacao}
          {p.conta ? ` · ${p.conta}` : ""}
        </p>
      </div>
      {p.acao}
    </li>
  );
}

const NOMES_GOOGLE: Record<ServicoGoogle, string> = {
  gmail: "Gmail",
  drive: "Google Drive",
};

function LinhaDoGoogle({ s, admin }: { s: ServicoGoogle; admin: boolean }) {
  const nome = NOMES_GOOGLE[s];
  const gmail = useServicoGoogle(s);
  const conectar = useConectarGoogle(s);
  const desconectar = useDesconectarGoogle(s);
  const d = gmail.data;
  if (d === undefined) {
    return (
      <Linha
        nome={nome}
        situacao={gmail.isError ? `Não foi possível ler o ${nome}` : "Lendo…"}
        atencao={gmail.isError}
      />
    );
  }
  if (!d.configurada)
    return (
      <Linha
        nome={nome}
        situacao="Não configurado neste servidor"
        atencao={false}
      />
    );
  const caiu = d.conectada && d.erro !== undefined;
  const acao = !admin ? undefined : !d.conectada || caiu ? (
    <Button
      className="h-8 px-3 text-xs"
      disabled={conectar.isPending}
      onClick={() => conectar.mutate()}
    >
      {caiu ? "Reconectar" : "Conectar"}
    </Button>
  ) : (
    <Button
      variante="contorno"
      className="h-8 px-3 text-xs"
      disabled={desconectar.isPending}
      onClick={() => desconectar.mutate()}
    >
      Desconectar
    </Button>
  );
  return (
    <>
      <Linha
        nome={nome}
        conta={d.endereco}
        situacao={
          !d.conectada
            ? "Desconectada"
            : caiu
              ? "Precisa reconectar"
              : "Conectada"
        }
        atencao={caiu}
        acao={acao}
      />
      {(conectar.isError || desconectar.isError) && (
        <p role="alert" className="pb-2 text-xs text-atencao">
          {conectar.isError
            ? "Não foi possível abrir o Google."
            : `Não foi possível desconectar o ${nome}.`}
        </p>
      )}
    </>
  );
}

function Lista({ admin }: { admin: boolean }) {
  const q = useConexoesDoEscritorio();
  if (q.isPending) {
    return (
      <Carregando rotulo="Lendo as conexões">
        <Esqueleto className="h-32 w-full" />
      </Carregando>
    );
  }
  if (q.isError) {
    return (
      <EstadoErro
        mensagem="Não foi possível ler as conexões do escritório."
        aoTentar={() => void q.refetch()}
      />
    );
  }
  return (
    <ul className="divide-y">
      {q.data.length === 0 && (
        <EstadoVazio titulo="Nenhuma conexão cadastrada" />
      )}
      {q.data.map((c) => (
        <Linha
          key={c.tipo}
          nome={NOMES[c.tipo]}
          conta={c.conta}
          situacao={SITUACOES[c.situacao]}
          atencao={c.situacao === "caiu" || c.situacao === "vence_logo"}
          // WhatsApp, Instagram e Outlook conectam por código ou token: o passo a passo fica em Conexões
          acao={
            admin && c.situacao !== "conectado" ? (
              <a
                href={
                  c.tipo === "outlook" || c.tipo === "google_agenda"
                    ? `/conexoes?aberto=${c.tipo}`
                    : "/conexoes"
                }
                className="text-xs underline focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none"
              >
                Conectar
              </a>
            ) : undefined
          }
        />
      ))}
      <LinhaDoGoogle s="gmail" admin={admin} />
      <LinhaDoGoogle s="drive" admin={admin} />
    </ul>
  );
}

// "Conectores" na conversa com o agente (Thiago, 16/12/2026): o que está ligado sem sair do chat
export function Conectores() {
  const [aberto, setAberto] = useState(false);
  const admin = useSouAdmin().data === true;
  return (
    <div className="relative">
      <Button
        variante="contorno"
        className="h-8 px-3 text-xs"
        aria-expanded={aberto}
        onClick={() => setAberto(!aberto)}
      >
        Conectores
      </Button>
      {aberto && (
        <section
          aria-label="Conectores"
          className="absolute right-0 z-20 mt-2 w-80 rounded-md border bg-background p-3 shadow-md"
        >
          <Lista admin={admin} />
          {!admin && (
            <p className="pt-2 text-xs text-muted-foreground">
              Só o admin conecta e desconecta.
            </p>
          )}
        </section>
      )}
    </div>
  );
}
