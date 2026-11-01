import { cn } from "cn";
import { useState } from "react";

import { Button } from "@/ui/button";
import { Input } from "@/ui/input";

import { useAdicionarItem, useEditarItem, useRemoverItem } from "../api/barema";
import { DIA_E_HORA } from "../datas";
import { CATEGORIAS, corDoPreparo, type AudienciaDetalhe, type ItemBarema } from "../rotulos";
import { Icone } from "./icones";
import { Observacao } from "./observacao";

const ORDEM: ItemBarema["categoria"][] = ["geral", "conciliacao", "testemunhas"];
type Falhou = (mensagem: string) => void;

function QuemMarcou({ item }: { item: ItemBarema }) {
  if (item.status !== "concluido") return null;
  if (item.responsavel === undefined && item.concluidoEm === undefined) return null;
  return (
    <p className="mt-0.5 text-[11px] text-muted-foreground">
      {item.responsavel === undefined ? "" : `${item.responsavel.nome} · `}
      {item.concluidoEm !== undefined && DIA_E_HORA.format(new Date(item.concluidoEm))}
    </p>
  );
}

function Acoes(p: {
  item: ItemBarema;
  mostrarAnotar: boolean;
  aoAnotar: () => void;
  aoRemover: () => void;
}) {
  return (
    <div className="flex shrink-0 items-center gap-0.5 opacity-0 group-hover:opacity-100 focus-within:opacity-100">
      {p.mostrarAnotar && (
        <Button
          variante="fantasma"
          className="h-6 w-6 px-0"
          title="Adicionar observação"
          aria-label="Adicionar observação"
          onClick={p.aoAnotar}
        >
          <Icone nome="observacao" className="h-3.5 w-3.5" />
        </Button>
      )}
      <Button
        variante="fantasma"
        className="h-6 w-6 px-0 hover:text-destructive"
        title="Remover item"
        aria-label={`Remover ${p.item.rotulo}`}
        onClick={p.aoRemover}
      >
        <Icone nome="lixeira" className="h-3.5 w-3.5" />
      </Button>
    </div>
  );
}

function useItem(item: ItemBarema, falhou: Falhou) {
  const editar = useEditarItem();
  const remover = useRemoverItem();
  const aoFalhar = { onError: () => falhou("Não foi possível salvar o item. Tente de novo.") };
  const concluido = item.status === "concluido";
  return {
    concluido,
    gravando: editar.isPending,
    marcar: () =>
      editar.mutate(
        { id: item.id, edicao: { status: concluido ? "pendente" : "concluido" } },
        aoFalhar,
      ),
    anotar: (texto: string) => {
      if (texto.trim() === (item.observacao ?? "")) return;
      editar.mutate({ id: item.id, edicao: { observacao: texto.trim() || null } }, aoFalhar);
    },
    remover: () => remover.mutate(item.id, aoFalhar),
  };
}

function Item({ item, falhou }: { item: ItemBarema; falhou: Falhou }) {
  const acao = useItem(item, falhou);
  const [anotando, setAnotando] = useState(false);
  return (
    <li className="group -mx-2 flex items-start gap-2.5 rounded-md px-2 py-1.5 hover:bg-pairar">
      <input
        type="checkbox"
        aria-label={item.rotulo}
        checked={acao.concluido}
        disabled={acao.gravando}
        onChange={acao.marcar}
        className="mt-1 shrink-0"
      />
      <div className="min-w-0 flex-1">
        <span className={cn("text-sm", acao.concluido && "text-muted-foreground line-through")}>
          {item.rotulo}
        </span>
        <QuemMarcou item={item} />
        <Observacao
          item={item}
          anotando={anotando}
          aoAbrir={() => setAnotando(true)}
          aoSalvar={(texto) => {
            setAnotando(false);
            acao.anotar(texto);
          }}
        />
      </div>
      <Acoes
        item={item}
        mostrarAnotar={!anotando && (item.observacao ?? "") === ""}
        aoAnotar={() => setAnotando(true)}
        aoRemover={acao.remover}
      />
    </li>
  );
}

function NovoItem({ audienciaId, falhou }: { audienciaId: string; falhou: Falhou }) {
  const adicionar = useAdicionarItem(audienciaId);
  const [rotulo, setRotulo] = useState("");
  const enviar = () => {
    if (rotulo.trim() === "") return;
    adicionar.mutate(rotulo.trim(), {
      onSuccess: () => setRotulo(""),
      onError: () => falhou("Não foi possível adicionar o item. Tente de novo."),
    });
  };
  return (
    <div className="flex gap-2">
      <Input
        name="novoItem"
        aria-label="Novo item do barema"
        value={rotulo}
        maxLength={200}
        onChange={(e) => setRotulo(e.target.value)}
        onKeyDown={(e) => e.key === "Enter" && enviar()}
        placeholder="Adicionar item ao barema..."
        className="h-8"
      />
      <Button
        variante="contorno"
        className="h-8 px-3"
        aria-label="Adicionar item"
        disabled={rotulo.trim() === "" || adicionar.isPending}
        onClick={enviar}
      >
        <Icone nome="mais" className="h-3.5 w-3.5" />
      </Button>
    </div>
  );
}

function Progresso({ a }: { a: AudienciaDetalhe }) {
  const feitos = a.barema.filter((i) => i.status === "concluido").length;
  const completo = a.preparo === 100;
  return (
    <section
      className={cn(
        "rounded-lg border p-5",
        completo ? "border-emerald-500/30 bg-emerald-500/5" : "border-primary/30 bg-primary/5",
      )}
    >
      <div className="mb-2 flex items-center justify-between gap-3">
        <span className="text-sm font-medium">Preparação da audiência</span>
        <span className={cn("text-lg font-bold tabular-nums", corDoPreparo(a.preparo))}>
          {a.preparo}%
        </span>
      </div>
      <div className="h-2 overflow-hidden rounded-full bg-muted">
        <div
          className={cn("h-full", completo ? "bg-emerald-500" : "bg-primary")}
          style={{ width: `${a.preparo}%` }}
        />
      </div>
      <p className="mt-2 text-xs text-muted-foreground">
        {feitos} de {a.barema.length} itens concluídos
      </p>
    </section>
  );
}

// aba Preparação: o % vem da API; sem selo "IA" nos itens (spec 033, cenário 28)
export function Barema({ a }: { a: AudienciaDetalhe }) {
  const [erro, setErro] = useState<string>();
  return (
    <div className="space-y-4">
      <Progresso a={a} />
      {erro !== undefined && (
        <p role="alert" className="text-sm text-destructive">
          {erro}
        </p>
      )}
      {a.barema.length === 0 && (
        <p className="text-sm text-muted-foreground">Nenhum item no barema. Adicione abaixo.</p>
      )}
      {ORDEM.map((categoria) => {
        const itens = a.barema.filter((i) => i.categoria === categoria);
        return itens.length === 0 ? null : (
          <section key={categoria} className="rounded-lg border bg-card p-5">
            <h3 className="mb-3 text-sm font-semibold">{CATEGORIAS[categoria]}</h3>
            <ul className="space-y-0.5">
              {itens.map((item) => (
                <Item key={item.id} item={item} falhou={setErro} />
              ))}
            </ul>
          </section>
        );
      })}
      <NovoItem audienciaId={a.id} falhou={setErro} />
    </div>
  );
}
