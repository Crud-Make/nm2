import { useState } from "react";

import { AvisoDeFalha, Carregando, EstadoErro, Esqueleto } from "@/ui/estado";

import { type Janela, type PainelPosVenda as Painel, usePosVenda } from "../api/pos-venda";
import { dataLonga, quandoEmPalavras } from "../pos-venda";
import { JaFalamos } from "./ja-falamos";
import { Bloco, ItemPosVenda } from "./lista-de-ocasioes";
import { SemNascimento } from "./sem-nascimento";

const JANELAS: Janela[] = [7, 30, 60, 90];

function Cabecalho(p: { painel?: Painel; janela: Janela; aoTrocar: (j: Janela) => void }) {
  const pendente = p.painel?.aniversarios.length ?? 0;
  return (
    <section className="space-y-3 rounded-lg border bg-card p-4">
      <div className="flex flex-wrap items-baseline gap-2">
        <h2 className="text-sm font-semibold">Quem vale a pena chamar</h2>
        {p.painel && (
          <span className="text-xs text-muted-foreground">
            {pendente === 0
              ? "nada para lembrar nesta janela"
              : `${pendente} ${pendente === 1 ? "motivo" : "motivos"} de contato`}
          </span>
        )}
        <select
          aria-label="Janela"
          value={p.janela}
          onChange={(e) => p.aoTrocar(Number(e.target.value) as Janela)}
          className="ml-auto h-9 w-[190px] rounded-md border border-input bg-card px-2 text-sm"
        >
          {JANELAS.map((j) => (
            <option key={j} value={j}>
              Próximos {j} dias
            </option>
          ))}
        </select>
      </div>
      {p.painel && (
        <p className="rounded-md bg-muted p-3 text-xs text-muted-foreground">
          A Pós-venda olha para{" "}
          <span className="text-foreground tabular-nums">{p.painel.clientesNaBase}</span>{" "}
          {p.painel.clientesNaBase === 1 ? "cliente" : "clientes"}: pastas sem processo em
          andamento, que já passaram da fase de montagem. Nos últimos 30 dias o escritório registrou{" "}
          <span className="text-foreground tabular-nums">{p.painel.contatos30Dias}</span>{" "}
          {p.painel.contatos30Dias === 1 ? "contato" : "contatos"} de pós-venda.
        </p>
      )}
    </section>
  );
}

// benefício e marco dependem dos recebimentos (038) e o contrato os devolve null por enquanto
function Recebimentos() {
  return (
    <>
      <Bloco
        titulo="Acompanhamento do benefício"
        explica="Está caindo certo? O valor está correto? Uma vez por semestre, por cliente."
        vazio=""
        total={null}
      />
      <Bloco
        titulo="Marco do caso"
        explica="Aniversário da concessão. No primeiro ano abre a conversa sobre revisão."
        vazio=""
        total={null}
      />
    </>
  );
}

function Ocasioes({ painel }: { painel: Painel }) {
  const semData = painel.semNascimento.length > 0;
  return (
    <div className="grid gap-3 lg:grid-cols-2">
      <Bloco
        titulo="Aniversário"
        explica="Uma mensagem no dia. É o contato mais fácil de fazer e o que mais volta."
        vazio={
          semData
            ? "Nenhum aniversário nesta janela, e ainda falta a data de nascimento de parte dos clientes."
            : "Nenhum aniversário nesta janela."
        }
        total={painel.aniversarios.length}
      >
        {painel.aniversarios.map((a) => (
          <ItemPosVenda
            key={a.ocasiao + a.clienteId}
            item={{
              clienteId: a.clienteId,
              nome: a.nome,
              motivo: "aniversario",
              ocasiao: a.ocasiao,
              detalhe: `Faz ${a.idade} anos · ${dataLonga(a.data)}`,
              selo: quandoEmPalavras(a.dias),
            }}
          />
        ))}
      </Bloco>
      <Recebimentos />
      {semData && <SemNascimento pessoas={painel.semNascimento} />}
    </div>
  );
}

function Conteudo({ q }: { q: ReturnType<typeof usePosVenda> }) {
  if (q.isPending)
    return (
      <Carregando rotulo="Carregando a pós-venda">
        <Esqueleto className="h-64 w-full" />
      </Carregando>
    );
  if (q.isLoadingError)
    return (
      <EstadoErro
        mensagem="Não foi possível carregar a pós-venda."
        aoTentar={() => void q.refetch()}
      />
    );
  if (q.data.clientesNaBase === 0)
    return (
      <section className="rounded-lg border bg-card p-4">
        <p className="text-sm font-medium">Ainda não há ninguém na pós-venda.</p>
        <p className="mt-1.5 text-xs leading-relaxed text-muted-foreground">
          Entram aqui as pastas de cliente que não têm processo em andamento e que já passaram da
          fase de juntar documento, protocolar e assinar.
        </p>
        <a
          href="/controladoria"
          className="mt-3 inline-block text-xs text-canal-acento-texto hover:underline"
        >
          Abrir a Controladoria
        </a>
      </section>
    );
  return (
    <>
      <AvisoDeFalha consulta={q} />
      <Ocasioes painel={q.data} />
    </>
  );
}

export function PainelPosVenda() {
  const [janela, setJanela] = useState<Janela>(30);
  const q = usePosVenda(janela);
  return (
    <div className="min-w-0 space-y-4">
      <Cabecalho painel={q.data} janela={janela} aoTrocar={setJanela} />
      <Conteudo q={q} />
      {q.data && <JaFalamos itens={q.data.jaFalamos} />}
    </div>
  );
}
