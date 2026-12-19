import { useState } from "react";

import { Button } from "@/ui/button";
import { Carregando, EstadoErro, EstadoVazio, Esqueleto } from "@/ui/estado";
import { Input } from "@/ui/input";

import {
  corpoDe,
  useApagarModelo,
  useEditarModelo,
  useModelosBarema,
  type ModeloBarema,
} from "../api/barema";
import { useRotuloDaArea } from "../api/clientes";
import { Icone } from "./icones";
import { NovoModeloBarema } from "./novo-modelo-barema";

// BaremaManagerModal do NM ONE; só o admin abre (cenário 24)
export function GerenciarBaremas({ aoFechar }: { aoFechar: () => void }) {
  const [novo, setNovo] = useState(false);
  return (
    <div className="fixed inset-0 z-50 grid place-items-center bg-black/40 p-4">
      <div
        role="dialog"
        aria-modal="true"
        aria-labelledby="titulo-baremas"
        className="max-h-[85vh] w-full max-w-2xl space-y-3 overflow-y-auto rounded-xl border bg-card p-5 shadow-lg"
      >
        <h2
          id="titulo-baremas"
          className="flex items-center gap-2 font-semibold"
        >
          <Icone nome="prancheta" classe="size-5 text-primary" /> Gerenciar
          Baremas
        </h2>
        <p className="text-xs text-muted-foreground">
          Modelos de checklist configuráveis — crie quantos precisar, sem
          depender de mudança no código.
        </p>
        <ListaDeModelos />
        {novo ? (
          <NovoModeloBarema aoFechar={() => setNovo(false)} />
        ) : (
          <Button variante="contorno" onClick={() => setNovo(true)}>
            <Icone nome="mais" /> Novo barema
          </Button>
        )}
        <div className="flex justify-end pt-2">
          <Button variante="contorno" onClick={aoFechar}>
            Fechar
          </Button>
        </div>
      </div>
    </div>
  );
}

function ListaDeModelos() {
  const modelos = useModelosBarema();
  const [aberto, setAberto] = useState<string>();
  if (modelos.isPending) {
    return (
      <Carregando rotulo="Carregando modelos">
        <Esqueleto className="h-12" />
        <Esqueleto className="mt-2 h-12" />
      </Carregando>
    );
  }
  if (modelos.isError) {
    return (
      <EstadoErro
        mensagem="Não foi possível carregar os modelos de barema."
        aoTentar={() => void modelos.refetch()}
      />
    );
  }
  if (modelos.data.length === 0)
    return <EstadoVazio titulo="Nenhum barema ainda" />;
  return (
    <ul className="space-y-2">
      {modelos.data.map((m) => (
        <Modelo
          key={m.id}
          modelo={m}
          aberto={aberto === m.id}
          aoAlternar={() => setAberto(aberto === m.id ? undefined : m.id)}
        />
      ))}
    </ul>
  );
}

function Modelo(p: {
  modelo: ModeloBarema;
  aberto: boolean;
  aoAlternar: () => void;
}) {
  const rotuloDaArea = useRotuloDaArea();
  const { modelo } = p;
  const apagar = useApagarModelo();
  return (
    <li className="rounded-lg border p-3">
      <div className="flex items-center justify-between gap-2">
        <button
          type="button"
          aria-expanded={p.aberto}
          onClick={p.aoAlternar}
          className="flex min-w-0 flex-1 items-center gap-2 text-left"
        >
          <Icone
            nome={p.aberto ? "abaixo" : "proxima"}
            classe="size-3.5 shrink-0"
          />
          <span className="truncate text-sm font-medium">{modelo.nome}</span>
          {modelo.base && <Selo>Base — toda pasta</Selo>}
          {modelo.area !== undefined && (
            <Selo>{rotuloDaArea(modelo.area)}</Selo>
          )}
        </button>
        {!modelo.base && (
          <button
            type="button"
            aria-label={`Apagar o barema ${modelo.nome}`}
            disabled={apagar.isPending}
            onClick={() => apagar.mutate(modelo.id)}
            className="grid size-7 shrink-0 place-items-center rounded-lg text-muted-foreground hover:text-destructive"
          >
            <Icone nome="lixeira" classe="size-3.5" />
          </button>
        )}
      </div>
      {apagar.isError && <Falha>Não foi possível apagar o barema.</Falha>}
      {p.aberto && <ItensDoModelo modelo={modelo} />}
    </li>
  );
}

function ItensDoModelo({ modelo }: { modelo: ModeloBarema }) {
  const editar = useEditarModelo();
  const trocar = (itens: string[], depois?: () => void) =>
    editar.mutate(
      { id: modelo.id, corpo: corpoDe(modelo, itens) },
      { onSuccess: depois },
    );
  const adicionar = (novo: string, limpar: () => void) =>
    trocar([...modelo.itens, novo], limpar);
  return (
    <div className="mt-3 space-y-2 border-t pt-3">
      {modelo.itens.map((item, i) => (
        <div
          key={`${i}-${item}`}
          className="flex items-center justify-between gap-2 text-sm"
        >
          <span>{item}</span>
          <button
            type="button"
            aria-label={`Remover ${item}`}
            disabled={editar.isPending}
            onClick={() => trocar(modelo.itens.filter((_, j) => j !== i))}
            className="grid size-6 shrink-0 place-items-center rounded-md text-muted-foreground hover:text-destructive"
          >
            <Icone nome="fechar" classe="size-3" />
          </button>
        </div>
      ))}
      <NovoItem
        modelo={modelo}
        pendente={editar.isPending}
        aoAdicionar={adicionar}
      />
      {editar.isError && (
        <Falha>Não foi possível salvar o barema. Tente de novo.</Falha>
      )}
    </div>
  );
}

function NovoItem(p: {
  modelo: ModeloBarema;
  pendente: boolean;
  aoAdicionar: (rotulo: string, limpar: () => void) => void;
}) {
  const [rotulo, setRotulo] = useState("");
  const adicionar = () =>
    rotulo.trim() !== "" && p.aoAdicionar(rotulo.trim(), () => setRotulo(""));
  return (
    <div className="flex gap-2 pt-1">
      <Input
        value={rotulo}
        onChange={(e) => setRotulo(e.target.value)}
        onKeyDown={(e) => e.key === "Enter" && adicionar()}
        placeholder="Novo item do checklist"
        aria-label={`Novo item de ${p.modelo.nome}`}
        className="h-8 text-xs"
      />
      <Button
        className="h-8 px-3"
        aria-label="Adicionar item"
        disabled={p.pendente}
        onClick={adicionar}
      >
        <Icone nome="mais" classe="size-3.5" />
      </Button>
    </div>
  );
}

function Selo({ children }: { children: string }) {
  return (
    <span className="shrink-0 rounded-md border px-1.5 py-0.5 text-[10px] text-muted-foreground">
      {children}
    </span>
  );
}

function Falha({ children }: { children: string }) {
  return (
    <p role="alert" className="mt-2 text-xs text-destructive">
      {children}
    </p>
  );
}
