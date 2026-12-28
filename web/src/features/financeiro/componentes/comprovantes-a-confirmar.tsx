import { useMemo, useState } from "react";

import { Button } from "@/ui/button";
import { AvisoDeFalha, Carregando, EstadoErro, Esqueleto } from "@/ui/estado";
import { Input } from "@/ui/input";

import { useComprovantesAConfirmar, type Comprovante } from "../api/comprovantes";
import { dinheiro } from "../formatacao";
import { GRADE, LinhaDoComprovante } from "./linha-do-comprovante";

// quantos aparecem antes do "Ver mais"
const POR_VEZ = 6;

function filtrar(itens: Comprovante[], busca: string) {
  const q = busca.trim().toLowerCase();
  if (q === "") return itens;
  return itens.filter((c) =>
    [c.contato.nome, c.pagador ?? "", c.banco ?? ""].some((t) => t.toLowerCase().includes(q)),
  );
}

function Cabecalho() {
  return (
    <div
      className={`hidden border-b bg-muted/40 px-3 py-1.5 text-[11px] font-medium text-muted-foreground ${GRADE}`}
    >
      <span>Cliente</span>
      <span>Data do pagamento</span>
      <span className="text-right">Valor lido</span>
      <span>A qual parcela</span>
      <span className="sr-only">Ações</span>
    </div>
  );
}

function Rodape(p: {
  mostrarBotao: boolean;
  todos: boolean;
  escondidos: number;
  alternar: () => void;
}) {
  return (
    <div className="flex flex-wrap items-center gap-3">
      <p className="text-[11px] text-muted-foreground">
        Leitura nítida com valor igual ao da parcela dá baixa sozinha; aqui ficam só os que precisam
        de você.
      </p>
      {p.mostrarBotao ? (
        <Button variante="fantasma" className="ml-auto h-7 text-xs" onClick={p.alternar}>
          {p.todos ? "Mostrar menos" : `Ver mais ${p.escondidos}`}
        </Button>
      ) : null}
    </div>
  );
}

function Lista({ itens, aoDecidir }: { itens: Comprovante[]; aoDecidir: (a: string) => void }) {
  const [busca, setBusca] = useState("");
  const [todos, setTodos] = useState(false);
  const filtrados = useMemo(() => filtrar(itens, busca), [itens, busca]);
  const visiveis = todos || busca !== "" ? filtrados : filtrados.slice(0, POR_VEZ);
  const escondidos = filtrados.length - visiveis.length;
  return (
    <>
      {itens.length > POR_VEZ ? (
        <Input
          aria-label="Buscar cliente ou banco"
          placeholder="Buscar cliente ou banco"
          value={busca}
          onChange={(e) => setBusca(e.target.value)}
          className="h-8 text-xs sm:w-56"
        />
      ) : null}
      <div className="overflow-hidden rounded-md border">
        <Cabecalho />
        {visiveis.length === 0 ? (
          <p className="px-3 py-6 text-center text-xs text-muted-foreground">
            Nenhum comprovante com “{busca}”. Tente outro trecho do nome.
          </p>
        ) : (
          <ul className="divide-y">
            {visiveis.map((c) => (
              <LinhaDoComprovante key={c.id} c={c} aoDecidir={aoDecidir} />
            ))}
          </ul>
        )}
      </div>
      <Rodape
        mostrarBotao={busca === "" && filtrados.length > POR_VEZ}
        todos={todos}
        escondidos={escondidos}
        alternar={() => setTodos((v) => !v)}
      />
    </>
  );
}

function Conteudo({ aoDecidir }: { aoDecidir: (a: string) => void }) {
  const lista = useComprovantesAConfirmar();
  if (lista.isPending) {
    return (
      <Carregando rotulo="Carregando os comprovantes">
        <Esqueleto className="h-24 w-full" />
      </Carregando>
    );
  }
  if (lista.isLoadingError) {
    return (
      <EstadoErro
        mensagem="Não foi possível carregar os comprovantes."
        aoTentar={() => void lista.refetch()}
      />
    );
  }
  if (lista.data.length === 0) {
    return (
      <div className="space-y-1 rounded-lg bg-muted/40 p-4">
        <p className="text-sm">Nada esperando decisão.</p>
        <p className="text-xs text-muted-foreground">
          Quando um cliente mandar um comprovante no WhatsApp, o valor e a data são lidos
          automaticamente e o comprovante aparece aqui para você confirmar.
        </p>
      </div>
    );
  }
  return (
    <>
      <AvisoDeFalha consulta={lista} />
      <Lista itens={lista.data} aoDecidir={aoDecidir} />
    </>
  );
}

function Subtitulo() {
  const lista = useComprovantesAConfirmar();
  const itens = lista.data ?? [];
  if (itens.length === 0)
    return <p className="text-xs text-muted-foreground">Nenhum comprovante esperando decisão</p>;
  const total = itens.reduce((s, c) => s + (c.valorCentavos ?? 0), 0);
  return (
    <p className="text-xs text-muted-foreground">
      Chegaram pelo WhatsApp · <span className="tabular-nums">{dinheiro(total)}</span> no total
      <span className="ml-2 rounded-md bg-atencao-fundo px-2 py-0.5 font-semibold text-atencao tabular-nums">
        {itens.length}
      </span>
    </p>
  );
}

export function ComprovantesAConfirmar() {
  const [aviso, setAviso] = useState("");
  return (
    <section
      aria-labelledby="titulo-comprovantes"
      className="flex min-w-0 flex-col gap-2 rounded-md border bg-card p-3"
    >
      <header>
        <h2 id="titulo-comprovantes" className="text-sm font-semibold">
          Comprovantes a confirmar
        </h2>
        <Subtitulo />
      </header>
      {aviso !== "" ? (
        <p role="status" className="text-sm">
          {aviso}
        </p>
      ) : null}
      <Conteudo aoDecidir={setAviso} />
    </section>
  );
}
