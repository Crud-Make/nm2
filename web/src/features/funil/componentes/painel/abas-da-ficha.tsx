import { useState, type ReactNode } from "react";

import type { paths } from "@/api/esquema";
import { cn } from "cn";
import { Carregando, EstadoErro, EstadoVazio, Esqueleto } from "@/ui/estado";

import {
  useArquivos,
  useHistoricoEtapas,
  useMensagens,
  useReunioesDoContato,
  useTarefasDoContato,
  type Arquivo,
  type Mensagem,
  type TrocaDeEtapa,
  type TipoDeArquivo,
} from "../../api/ficha";
import { useConversa } from "../../api/parecer";
import type { ContatoDoPainel } from "./painel-do-contato";

const quando = (iso: string) =>
  new Date(iso).toLocaleString("pt-BR", {
    dateStyle: "short",
    timeStyle: "short",
  });

function Lendo({ rotulo }: { rotulo: string }) {
  return (
    <Carregando rotulo={rotulo}>
      <div className="space-y-2 p-4">
        <Esqueleto className="h-4 w-2/3" />
        <Esqueleto className="h-4 w-1/2" />
        <Esqueleto className="h-16 w-full" />
      </div>
    </Carregando>
  );
}

function Linha({ rotulo, children }: { rotulo: string; children: ReactNode }) {
  return (
    <div className="grid grid-cols-[8rem_1fr] gap-2 py-1.5">
      <dt className="text-xs text-muted-foreground">{rotulo}</dt>
      <dd className="min-w-0 text-sm break-words">{children}</dd>
    </div>
  );
}

const ATENDIMENTO = {
  ia: "Agente de IA",
  aguardando_humano: "Esperando a equipe",
  humano: "Equipe",
};

export function AbaDados({ contato }: { contato: ContatoDoPainel }) {
  const conversa = useConversa(contato.conversaId);
  if (conversa.isPending && contato.conversaId !== undefined)
    return <Lendo rotulo="Lendo a ficha" />;
  if (conversa.isError) {
    return (
      <EstadoErro
        mensagem="Não foi possível ler a ficha."
        aoTentar={() => void conversa.refetch()}
      />
    );
  }
  const c = conversa.data;
  const responsavel = c?.assumidaPor?.nome ?? contato.responsavel?.nome;
  return (
    <dl className="divide-y px-4 py-2">
      <Linha rotulo="Nome">
        {contato.nome !== "" ? contato.nome : "Sem nome"}
      </Linha>
      <Linha rotulo="Telefone">
        <span className="tabular-nums">{contato.telefone}</span>
      </Linha>
      {c?.contato.usuario !== undefined && (
        <Linha rotulo="Instagram">@{c.contato.usuario}</Linha>
      )}
      <Linha rotulo="Etapa">
        {contato.etapaRotulo}
        {contato.etapaDesde !== undefined && (
          <span className="text-muted-foreground">
            {" "}
            desde {quando(contato.etapaDesde)}
          </span>
        )}
      </Linha>
      {contato.perdidoEm !== undefined && (
        <Linha rotulo="Perdido em">
          {quando(contato.perdidoEm)}
          {contato.motivoTexto !== undefined && ` · ${contato.motivoTexto}`}
        </Linha>
      )}
      <Linha rotulo="Responsável">{responsavel ?? "Ninguém assumiu"}</Linha>
      {c !== undefined && (
        <Linha rotulo="Quem atende">
          {c.agente?.nome ?? ATENDIMENTO[c.atendimento]}
        </Linha>
      )}
      {c !== undefined && (
        <Linha rotulo="Tipo">
          {c.tipoContato === "cliente" ? "Cliente" : "Lead"}
        </Linha>
      )}
      <Linha rotulo="Origem">{c?.origem ?? "Não informada"}</Linha>
      <Linha rotulo="Etiquetas">
        {c === undefined || c.etiquetas.length === 0 ? (
          <span className="text-muted-foreground">Nenhuma</span>
        ) : (
          <span className="flex flex-wrap gap-1">
            {c.etiquetas.map((e) => (
              <span key={e} className="rounded border px-1.5 text-xs">
                {e}
              </span>
            ))}
          </span>
        )}
      </Linha>
    </dl>
  );
}

interface Momento {
  em: string;
  chave: string;
  titulo: string;
  texto?: string;
}

const AUTOR = { cliente: "Cliente", ia: "Agente de IA", humano: "Equipe" };

function daMensagem(m: Mensagem): Momento {
  const autor =
    m.autorNome ?? (m.autor !== undefined ? AUTOR[m.autor] : "Cliente");
  const texto = m.texto ?? m.midia?.legenda ?? m.midia?.nomeArquivo;
  return {
    em: m.enviadaEm,
    chave: m.id,
    titulo: autor,
    texto: texto ?? `(${m.tipo})`,
  };
}

// mensagens recentes, a entrada na etapa atual e a perda; o histórico de etapas anteriores não é guardado
const MOTIVO: Record<string, string> = {
  entrada: "Entrou no funil",
  nao_lead: "Saiu do funil (não é lead)",
  reaberto: "Reaberto",
  etapa_apagada: "Etapa apagada",
};

function daTroca(t: TrocaDeEtapa): Momento {
  const motivo = t.motivo ?? "";
  const titulo = motivo.startsWith("perdido")
    ? `Marcado como perdido em ${t.etapaDeRotulo ?? "etapa apagada"}`
    : t.etapaParaId === null
      ? (MOTIVO[motivo] ?? "Saiu do funil")
      : `${MOTIVO[motivo] ?? "Movido"}: ${t.etapaDeRotulo ?? "fora do funil"} → ${t.etapaParaRotulo ?? "etapa apagada"}`;
  return {
    em: t.criadoEm,
    chave: t.id,
    titulo,
    texto: `por ${t.movidoPorNome ?? "sistema ou agente"}`,
  };
}

export function AbaLinhaDoTempo({ contato }: { contato: ContatoDoPainel }) {
  const mensagens = useMensagens(contato.conversaId);
  const trocas = useHistoricoEtapas(contato.contatoId);
  if (
    (mensagens.isPending && contato.conversaId !== undefined) ||
    trocas.isPending
  ) {
    return <Lendo rotulo="Lendo a linha do tempo" />;
  }
  if (mensagens.isError || trocas.isError) {
    return (
      <EstadoErro
        mensagem="Não foi possível ler a linha do tempo."
        aoTentar={() =>
          void Promise.all([mensagens.refetch(), trocas.refetch()])
        }
      />
    );
  }
  const momentos: Momento[] = [
    ...(mensagens.data ?? []).map(daMensagem),
    ...trocas.data.map(daTroca),
  ];
  momentos.sort((a, b) => b.em.localeCompare(a.em));
  if (momentos.length === 0)
    return <EstadoVazio titulo="Nada aconteceu com este contato ainda." />;
  return (
    <ol className="space-y-3 p-4">
      {momentos.map((m) => (
        <li key={m.chave} className="border-l-2 pl-3">
          <p className="text-xs text-muted-foreground">
            <span className="font-medium text-foreground">{m.titulo}</span> ·{" "}
            {quando(m.em)}
          </p>
          {m.texto !== undefined && (
            <p className="mt-0.5 line-clamp-3 text-sm">{m.texto}</p>
          )}
        </li>
      ))}
    </ol>
  );
}

const BANT = [
  ["orcamento", "Orçamento"],
  ["decisor", "Decisor"],
  ["necessidade", "Necessidade"],
  ["prazo", "Prazo"],
] as const;

export function QualificacaoBant({ contatoId }: { contatoId: string }) {
  const reunioes = useReunioesDoContato(contatoId);
  if (reunioes.isPending) return <Lendo rotulo="Lendo a qualificação" />;
  if (reunioes.isError) {
    return (
      <EstadoErro
        mensagem="Não foi possível ler a qualificação."
        aoTentar={() => void reunioes.refetch()}
      />
    );
  }
  const q = reunioes.data.find((r) => r.analise?.qualificacao !== undefined)
    ?.analise?.qualificacao;
  return (
    <section className="border-t p-4">
      <h3 className="mb-2 text-xs font-medium text-muted-foreground">
        Qualificação (BANT)
      </h3>
      {q === undefined ? (
        <p className="text-sm text-muted-foreground">
          Sai da análise da reunião de venda; nenhuma foi analisada ainda.
        </p>
      ) : (
        <dl className="divide-y">
          {BANT.map(([chave, rotulo]) => (
            <Linha key={chave} rotulo={rotulo}>
              {q[chave] ?? (
                <span className="text-muted-foreground">Não foi dito</span>
              )}
            </Linha>
          ))}
        </dl>
      )}
    </section>
  );
}

const STATUS = {
  pendente: "Pendente",
  em_andamento: "Em andamento",
  concluida: "Concluída",
};

export function AbaTarefas({ contatoId }: { contatoId: string }) {
  const tarefas = useTarefasDoContato(contatoId);
  if (tarefas.isPending) return <Lendo rotulo="Lendo as tarefas" />;
  if (tarefas.isError) {
    return (
      <EstadoErro
        mensagem="Não foi possível ler as tarefas."
        aoTentar={() => void tarefas.refetch()}
      />
    );
  }
  if (tarefas.data.itens.length === 0) {
    return (
      <EstadoVazio titulo="Nenhuma tarefa ou compromisso com este contato." />
    );
  }
  return (
    <ul className="divide-y">
      {tarefas.data.itens.map((t) => {
        const data = t.inicio ?? t.prazo;
        return (
          <li key={t.id} className="px-4 py-2.5">
            <p className="text-sm">{t.descricao}</p>
            <p className="mt-0.5 text-xs text-muted-foreground">
              {t.inicio !== undefined ? "Na agenda" : "Prazo"}
              {data !== undefined ? ` ${quando(data)}` : " sem data"} ·{" "}
              {STATUS[t.status]}
              {t.responsavel !== undefined && ` · ${t.responsavel.nome}`}
              {t.fatal && (
                <span className="font-medium text-atencao">
                  {" "}
                  · vence em até 48 h
                </span>
              )}
            </p>
          </li>
        );
      })}
      {tarefas.data.total > tarefas.data.itens.length && (
        <li className="px-4 py-2 text-xs text-muted-foreground">
          Mostrando {tarefas.data.itens.length} de {tarefas.data.total}.
        </li>
      )}
    </ul>
  );
}

const TIPOS: { tipo: TipoDeArquivo; rotulo: string }[] = [
  { tipo: "documento", rotulo: "Documentos" },
  { tipo: "arquivo", rotulo: "Mídias" },
  { tipo: "link", rotulo: "Links" },
];

// o <a> baixa com o cookie da sessão; o caminho vem do contrato
const rotaDaMidia = "/v1/mensagens/{id}/midia" satisfies keyof paths;

function nomeDoArquivo(a: Arquivo): string {
  return (
    a.url ??
    a.midia?.nomeArquivo ??
    a.midia?.legenda ??
    `${a.tipo} de ${quando(a.enviadaEm)}`
  );
}

export function AbaArquivos({
  conversaId,
}: {
  conversaId: string | undefined;
}) {
  const [tipo, setTipo] = useState<TipoDeArquivo>("documento");
  const arquivos = useArquivos(conversaId, tipo);
  if (conversaId === undefined)
    return <EstadoVazio titulo="Este contato não tem conversa." />;
  return (
    <div>
      <div
        role="tablist"
        aria-label="Tipo de arquivo"
        className="flex gap-1 px-4 pt-2"
      >
        {TIPOS.map((t) => (
          <button
            key={t.tipo}
            type="button"
            role="tab"
            aria-selected={tipo === t.tipo}
            onClick={() => setTipo(t.tipo)}
            className="rounded-md px-2 py-1 text-xs text-muted-foreground aria-selected:bg-muted aria-selected:text-foreground"
          >
            {t.rotulo}
          </button>
        ))}
      </div>
      {arquivos.isPending ? (
        <Lendo rotulo="Lendo os arquivos" />
      ) : arquivos.isError ? (
        <EstadoErro
          mensagem="Não foi possível ler os arquivos."
          aoTentar={() => void arquivos.refetch()}
        />
      ) : arquivos.data.length === 0 ? (
        <EstadoVazio titulo="Nada deste tipo na conversa." />
      ) : (
        <ul className="divide-y">
          {arquivos.data.map((a) => (
            <li
              key={`${a.mensagemId}-${nomeDoArquivo(a)}`}
              className="flex items-center gap-2 px-4 py-2"
            >
              <a
                href={
                  a.url ??
                  `${rotaDaMidia.replace("{id}", encodeURIComponent(a.mensagemId))}?baixar=true`
                }
                target="_blank"
                rel="noreferrer"
                className={cn(
                  "min-w-0 flex-1 truncate text-sm underline-offset-2 hover:underline",
                  a.midia?.disponivel === false &&
                    "pointer-events-none text-muted-foreground",
                )}
              >
                {nomeDoArquivo(a)}
              </a>
              <span className="shrink-0 text-xs text-muted-foreground">
                {a.direcao === "recebida" ? "do cliente" : "enviado"} ·{" "}
                {quando(a.enviadaEm)}
              </span>
            </li>
          ))}
        </ul>
      )}
    </div>
  );
}
