import { useState } from "react";

import { Button } from "@/ui/button";
import { Carregando, EstadoErro, EstadoVazio, Esqueleto } from "@/ui/estado";
import { Input } from "@/ui/input";

import {
  useAprovarPrioridades,
  useBomDia,
  useRefazerBomDia,
  useRegistrosDaSituacao,
  type BomDia,
  type Situacao,
  type TipoSituacao,
} from "../api/bom-dia";

const ROTULOS: Record<TipoSituacao, string> = {
  valor_em_atraso: "em honorários atrasados",
  processos_revisao: "processos para revisão prioritária",
  contratos_sem_responsavel: "contratos fechados sem responsável",
  oportunidades_sem_acompanhamento: "oportunidades sem acompanhamento há 48 h",
  conversao_comercial: "na conversão comercial contra a semana passada",
};

const reais = (centavos: number) =>
  (centavos / 100).toLocaleString("pt-BR", { style: "currency", currency: "BRL" });

function Numero({ s }: { s: Situacao }) {
  if (s.valorCentavos != null) return <>{reais(s.valorCentavos)}</>;
  if (s.variacao != null) {
    return <>{s.variacao > 0 ? "↑" : "↓"} {Math.abs(s.variacao)} p.p.</>;
  }
  return <>{s.quantidade}</>;
}

// o link sai do tipo + id (o back só dá o id certo); conversão não tem registro próprio
export function linkDoRegistro(tipo: TipoSituacao, r: { id: string; nome: string; link: string }) {
  switch (tipo) {
    case "oportunidades_sem_acompanhamento":
    case "contratos_sem_responsavel":
      return `/funil-vendas?contato=${encodeURIComponent(r.id)}`;
    case "valor_em_atraso":
      return `/financeiro?${new URLSearchParams({ parcela: r.id, busca: r.nome })}`;
    case "processos_revisao":
      return `/processos?aberto=${encodeURIComponent(r.id)}`;
    default:
      return r.link;
  }
}

function Registros({ tipo, aoFechar }: { tipo: TipoSituacao; aoFechar: () => void }) {
  const consulta = useRegistrosDaSituacao(tipo);
  return (
    <aside
      aria-label={ROTULOS[tipo]}
      className="fixed inset-y-0 right-0 z-40 w-full max-w-md space-y-3 overflow-y-auto border-l bg-background p-4 shadow-lg"
    >
      <header className="flex items-center justify-between">
        <h3 className="font-semibold">{ROTULOS[tipo]}</h3>
        <Button variante="fantasma" className="h-7 px-2 text-xs" onClick={aoFechar}>Fechar</Button>
      </header>
      {consulta.isPending && (
        <Carregando rotulo="Carregando os registros"><Esqueleto className="h-24" /></Carregando>
      )}
      {consulta.isError && (
        <EstadoErro mensagem="Não deu para abrir os registros." aoTentar={() => void consulta.refetch()} />
      )}
      {consulta.data?.itens.length === 0 && <EstadoVazio
          titulo={tipo === "conversao_comercial" ? "A conversão é uma taxa da semana; abra o funil para ver os leads." : "Nenhum registro agora."}
        />}
      <ul className="divide-y text-sm">
        {consulta.data?.itens.map((r) => (
          <li key={r.id} className="py-2">
            <a href={linkDoRegistro(tipo, r)} className="font-medium text-primary hover:underline">{r.nome}</a>
            <p className="text-xs text-muted-foreground">{r.motivo}</p>
          </li>
        ))}
      </ul>
    </aside>
  );
}

function Prioridades({ dados }: { dados: BomDia }) {
  const [editando, setEditando] = useState(false);
  const [itens, setItens] = useState<string[]>(() => dados.prioridades.map((p) => p.texto));
  const aprovar = useAprovarPrioridades();
  const original = dados.prioridades.map((p) => p.texto);
  const lista = editando ? itens : original;
  if (original.length === 0 && !editando) return null;

  const mover = (i: number, d: number) =>
    setItens((xs) => {
      const j = i + d;
      if (j < 0 || j >= xs.length) return xs;
      const c = [...xs];
      c.splice(j, 0, ...c.splice(i, 1));
      return c;
    });

  return (
    <div className="space-y-2 pt-2">
      <h3 className="text-xs font-semibold uppercase tracking-wider text-muted-foreground">
        Prioridades sugeridas {dados.aprovadas && "· aprovadas"}
      </h3>
      <ol className="space-y-1">
        {lista.map((texto, i) => (
          <li key={i} className="flex items-center gap-2">
            <span className="w-4 tabular-nums text-muted-foreground">{i + 1}.</span>
            {editando ? (
              <>
                <Input
                  aria-label={`Prioridade ${i + 1}`}
                  maxLength={300}
                  value={texto}
                  onChange={(e) => setItens((xs) => xs.map((x, k) => (k === i ? e.target.value : x)))}
                />
                <Button variante="fantasma" className="h-7 px-2" aria-label="Subir" onClick={() => mover(i, -1)}>↑</Button>
                <Button variante="fantasma" className="h-7 px-2" aria-label="Descer" onClick={() => mover(i, 1)}>↓</Button>
                <Button variante="fantasma" className="h-7 px-2 text-xs" onClick={() => setItens((xs) => xs.filter((_, k) => k !== i))}>Remover</Button>
              </>
            ) : (
              <span>{texto}</span>
            )}
          </li>
        ))}
      </ol>
      {aprovar.isError && <p role="alert" className="text-xs text-destructive">Não deu para aprovar. Tente de novo.</p>}
      <div className="flex gap-2">
        {editando && itens.length < 5 && (
          <Button variante="contorno" className="h-7 px-3 text-xs" onClick={() => setItens((xs) => [...xs, ""])}>
            Adicionar item
          </Button>
        )}
        {!editando && (
          <Button variante="contorno" className="h-7 px-3 text-xs" onClick={() => { setItens(original); setEditando(true); }}>
            Ajustar
          </Button>
        )}
        <Button
          className="h-7 px-3 text-xs"
          disabled={aprovar.isPending || (editando && itens.some((x) => x.trim() === ""))}
          onClick={() =>
            aprovar.mutate(lista.map((x) => x.trim()), { onSuccess: () => setEditando(false) })
          }
        >
          {aprovar.isPending ? "Aprovando…" : "Aprovar"}
        </Button>
      </div>
    </div>
  );
}

export function BomDiaDoCaco() {
  const consulta = useBomDia();
  const refazer = useRefazerBomDia();
  const [aberta, setAberta] = useState<TipoSituacao | null>(null);
  const dados = consulta.data;
  return (
    <section className="space-y-2 rounded-lg border p-3.5 text-sm" aria-label="Bom dia do Caco">
      <header className="flex items-center gap-3">
        <h2 className="font-semibold">{dados?.saudacao ?? "Bom dia"}</h2>
        <Button
          variante="contorno"
          className="ml-auto h-7 px-3 text-xs"
          disabled={refazer.isPending || consulta.isPending}
          onClick={() => refazer.mutate()}
        >
          {refazer.isPending ? "Refazendo…" : "Refazer"}
        </Button>
      </header>
      {consulta.isPending && (
        <Carregando rotulo="Carregando o bom dia"><Esqueleto className="h-20" /></Carregando>
      )}
      {(consulta.isError || refazer.isError) && (
        <EstadoErro
          mensagem="O bom dia está indisponível agora."
          aoTentar={() => (consulta.isError ? void consulta.refetch() : refazer.mutate())}
        />
      )}
      {dados !== undefined && !consulta.isError && (
        <>
          {dados.texto ? <p className="text-muted-foreground">{dados.texto}</p> : null}
          {dados.situacoes.length === 0 ? (
            <p className="text-muted-foreground">Nada pendente hoje.</p>
          ) : (
            <ul className="flex flex-wrap gap-2">
              {dados.situacoes.map((s) => (
                <li key={s.tipo}>
                  <button
                    type="button"
                    onClick={() => setAberta(s.tipo)}
                    className="rounded-md border px-3 py-2 text-left hover:bg-muted"
                  >
                    <span className="block text-base font-semibold tabular-nums"><Numero s={s} /></span>
                    <span className="text-xs text-muted-foreground">{ROTULOS[s.tipo]}</span>
                  </button>
                </li>
              ))}
            </ul>
          )}
          {dados.fontesSemDados.length > 0 && (
            <p className="text-xs text-muted-foreground">
              Fonte ainda sem dados: {dados.fontesSemDados.map((t) => ROTULOS[t]).join("; ")}.
            </p>
          )}
          <Prioridades key={dados.geradoEm} dados={dados} />
        </>
      )}
      {aberta !== null && <Registros tipo={aberta} aoFechar={() => setAberta(null)} />}
    </section>
  );
}
