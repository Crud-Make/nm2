import { cn } from "cn";
import { useState } from "react";

import { Button } from "@/ui/button";
import { Esqueleto } from "@/ui/estado";
import { Input } from "@/ui/input";
import { Label } from "@/ui/label";

import {
  mensagemDoErro,
  usePastas,
  type Guardado,
  type PastaDoGuardar,
  type PastaEncontrada,
} from "../api/guardar";
import { estaNoCelular } from "../lib/conversores/arquivo";

// Partes do "Guardar na pasta" (NM ONE src/components/documentos/GuardarNaPasta.tsx:67-200).
interface PropsDoBotao {
  pasta: PastaDoGuardar | null;
  guardando: boolean;
  erro: unknown;
  aoGuardar: () => void;
}

export function BotaoDeGuardar({ pasta, guardando, erro, aoGuardar }: PropsDoBotao) {
  const rotulo = guardando
    ? "Guardando…"
    : pasta
      ? `Guardar na pasta de ${pasta.nome.split(" ")[0]}`
      : "Escolha a pasta do cliente";
  return (
    <>
      {erro !== null && (
        <p role="alert" className="text-sm text-destructive">
          {mensagemDoErro(erro)}
        </p>
      )}
      <Button disabled={pasta === null || guardando} onClick={aoGuardar}>
        {rotulo}
      </Button>
    </>
  );
}

interface PropsDoGuardou {
  nome: string;
  pasta: PastaDoGuardar;
  feito: { guardado: Guardado; item?: string };
  aoAbrirPasta: (pastaId: string) => void;
}

export function Guardou({ nome, pasta, feito, aoAbrirPasta }: PropsDoGuardou) {
  const marcou = feito.item !== undefined && !feito.guardado.itemFalhou;
  return (
    <div role="status" className="flex flex-col gap-3 rounded-lg border p-4">
      <p className="text-sm font-semibold">Guardado na pasta</p>
      <p className="text-sm text-muted-foreground">
        <span className="font-medium text-foreground">{nome}</span> está nos anexos de{" "}
        <span className="font-medium text-foreground">{pasta.nome}</span>
        {marcou && <> e o item “{feito.item}” foi marcado no barema</>}.
      </p>
      {feito.guardado.itemFalhou && (
        <p className="text-sm text-destructive">
          O item “{feito.item}” não foi marcado. Marque na pasta.
        </p>
      )}
      <Button className="self-start" onClick={() => aoAbrirPasta(pasta.id)}>
        Abrir a pasta
      </Button>
    </div>
  );
}

export function Cabecalho() {
  return (
    <div>
      <p className="text-sm font-semibold">Guardar na pasta do cliente</p>
      <p className="mt-0.5 text-xs text-muted-foreground">
        O PDF entra nos anexos da pasta e fica disponível para toda a equipe.
      </p>
    </div>
  );
}

export function CampoDoNome({ nome, aoMudar }: { nome: string; aoMudar: (nome: string) => void }) {
  return (
    <div className="flex flex-col gap-1.5">
      <Label htmlFor="nome-do-documento" className="text-xs">
        Nome do arquivo
      </Label>
      <div className="flex items-center gap-2">
        <Input id="nome-do-documento" value={nome} onChange={(e) => aoMudar(e.target.value)} />
        <span className="text-xs text-muted-foreground">.pdf</span>
      </div>
    </div>
  );
}

export function PastaEscolhida({
  pasta,
  aoTrocar,
}: {
  pasta: PastaDoGuardar;
  aoTrocar: () => void;
}) {
  return (
    <div className="flex items-center gap-3 rounded-lg border border-primary/40 p-2.5">
      <div className="min-w-0 flex-1">
        <p className="truncate text-sm font-medium">{pasta.nome}</p>
        <p className="truncate text-[11px] text-muted-foreground">{pasta.cpfCnpj ?? pasta.area}</p>
      </div>
      <Button variante="fantasma" className="h-8 text-xs" onClick={aoTrocar}>
        Trocar
      </Button>
    </div>
  );
}

export function BuscaDePasta({ aoEscolher }: { aoEscolher: (pasta: PastaEncontrada) => void }) {
  const [busca, setBusca] = useState("");
  return (
    <div className="flex flex-col gap-1.5">
      <Label htmlFor="busca-de-pasta" className="text-xs">
        Pasta do cliente
      </Label>
      <Input
        id="busca-de-pasta"
        placeholder="Buscar pelo nome ou CPF"
        value={busca}
        onChange={(e) => setBusca(e.target.value)}
        autoFocus={!estaNoCelular()}
      />
      <div className="max-h-60 divide-y overflow-y-auto rounded-lg border">
        <ListaDePastas busca={busca.trim()} aoEscolher={aoEscolher} />
      </div>
    </div>
  );
}

interface PropsDaLista {
  busca: string;
  aoEscolher: (p: PastaEncontrada) => void;
}

function ListaDePastas({ busca, aoEscolher }: PropsDaLista) {
  const pastas = usePastas(busca);
  if (pastas.isPending) return <Esqueleto className="m-2 h-8" />;
  if (pastas.isError) {
    return (
      <div role="alert" className="flex items-center justify-between gap-2 px-3 py-3 text-xs">
        <span className="text-destructive">Não foi possível buscar as pastas.</span>
        <Button variante="contorno" className="h-7 text-xs" onClick={() => void pastas.refetch()}>
          Tentar de novo
        </Button>
      </div>
    );
  }
  if (pastas.data.length === 0) {
    return (
      <p className="px-4 py-5 text-center text-xs text-muted-foreground">
        {busca
          ? "Nenhum cliente com esse nome ou CPF."
          : "Nenhuma pasta de cliente ainda. As pastas são criadas na Controladoria."}
      </p>
    );
  }
  return pastas.data.map((p) => (
    <button
      key={p.id}
      type="button"
      onClick={() => aoEscolher(p)}
      className="hover:bg-accent/60 flex w-full flex-col px-3 py-2 text-left"
    >
      <span className="truncate text-sm">{p.nome}</span>
      {p.cpfCnpj && (
        <span className="text-[11px] text-muted-foreground tabular-nums">{p.cpfCnpj}</span>
      )}
    </button>
  ));
}

interface PropsDosItens {
  itens: { id: string; rotulo: string }[];
  escolhido: string | null;
  aoEscolher: (id: string | null) => void;
}

export function ItensPendentes({ itens, escolhido, aoEscolher }: PropsDosItens) {
  return (
    <div className="flex flex-col gap-2">
      <p className="text-xs font-medium">
        Este documento é…{" "}
        <span className="font-normal text-muted-foreground">(opcional, já marca no barema)</span>
      </p>
      <div className="flex flex-wrap gap-1.5">
        {itens.map((item) => {
          const ativo = escolhido === item.id;
          return (
            <button
              key={item.id}
              type="button"
              aria-pressed={ativo}
              onClick={() => aoEscolher(ativo ? null : item.id)}
              className={cn(
                "h-8 rounded-full border px-3 text-xs transition-colors",
                ativo
                  ? "border-primary bg-primary text-primary-foreground"
                  : "hover:border-primary/45",
              )}
            >
              {item.rotulo}
            </button>
          );
        })}
      </div>
    </div>
  );
}
