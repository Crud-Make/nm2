import { useState, type FormEvent } from "react";

import { ehStatus, ErroDaApi } from "@/api/erro";
import { Button } from "@/ui/button";
import { Input } from "@/ui/input";
import { Label } from "@/ui/label";

import {
  useAlterarDestino,
  useCriarDestino,
  type DestinoWebhook,
  type EventoWebhook,
} from "../api/destinos";
import { EVENTOS, TODOS_OS_EVENTOS } from "../rotulos";
import { SegredoNovo } from "./segredo-novo";

interface Valores {
  nome: string;
  url: string;
  eventos: EventoWebhook[];
}

export function FormularioDeDestino({ aoFechar }: { aoFechar: () => void }) {
  const criar = useCriarDestino();
  if (criar.data !== undefined) {
    return (
      <div className="max-w-md space-y-3 border-y py-4">
        <p className="text-sm">Destino {criar.data.nome} cadastrado.</p>
        <SegredoNovo valor={criar.data.segredo} />
        <Button variante="contorno" onClick={aoFechar}>
          Já copiei
        </Button>
      </div>
    );
  }
  return (
    <Campos
      rotulo="Novo destino"
      inicial={{ nome: "", url: "", eventos: ["lead.recebido"] }}
      acao="Cadastrar destino"
      ocupado={criar.isPending}
      erro={criar.error}
      aoSalvar={(v) => criar.mutate(v)}
      aoFechar={aoFechar}
    />
  );
}

export function EdicaoDeDestino(p: { destino: DestinoWebhook; aoFechar: () => void }) {
  const alterar = useAlterarDestino(p.destino.id);
  return (
    <Campos
      rotulo={`Editar ${p.destino.nome}`}
      inicial={p.destino}
      acao="Salvar destino"
      ocupado={alterar.isPending}
      erro={alterar.error}
      aoSalvar={(v) => alterar.mutate(v, { onSuccess: p.aoFechar })}
      aoFechar={p.aoFechar}
    />
  );
}

interface PropsDosCampos {
  rotulo: string;
  inicial: Valores;
  acao: string;
  ocupado: boolean;
  erro: Error | null;
  aoSalvar: (v: Valores) => void;
  aoFechar: () => void;
}

function Campos(p: PropsDosCampos) {
  const [nome, setNome] = useState(p.inicial.nome);
  const [url, setUrl] = useState(p.inicial.url);
  const [eventos, setEventos] = useState(p.inicial.eventos);
  const enviar = (e: FormEvent) => {
    e.preventDefault();
    p.aoSalvar({ nome: nome.trim(), url: url.trim(), eventos });
  };
  const urlRecusada = ehStatus(p.erro, 422);
  const invalido = nome.trim() === "" || url.trim() === "" || eventos.length === 0 || p.ocupado;
  return (
    <form onSubmit={enviar} className="max-w-md space-y-4 border-y py-4" aria-label={p.rotulo}>
      <div className="space-y-1.5">
        <Label htmlFor="destino-nome">Nome</Label>
        <Input
          id="destino-nome"
          value={nome}
          maxLength={80}
          placeholder="Planilha do escritório"
          onChange={(e) => setNome(e.target.value)}
        />
      </div>
      <CampoDaUrl valor={url} aoMudar={setUrl} erro={urlRecusada ? motivo(p.erro) : undefined} />
      <Eventos marcados={eventos} aoMudar={setEventos} />
      {p.erro !== null && !urlRecusada && (
        <p role="alert" className="text-sm text-destructive">
          Não foi possível salvar o destino. Tente de novo.
        </p>
      )}
      <div className="flex gap-2">
        <Button type="submit" disabled={invalido}>
          {p.acao}
        </Button>
        <Button variante="fantasma" onClick={p.aoFechar}>
          Cancelar
        </Button>
      </div>
    </form>
  );
}

function motivo(erro: Error | null): string {
  const titulo = erro instanceof ErroDaApi ? erro.titulo : undefined;
  return titulo ?? "URL recusada: use https e um endereço público.";
}

function CampoDaUrl(p: { valor: string; erro?: string; aoMudar: (v: string) => void }) {
  return (
    <div className="space-y-1.5">
      <Label htmlFor="destino-url">URL</Label>
      <Input
        id="destino-url"
        value={p.valor}
        maxLength={2000}
        placeholder="https://"
        aria-invalid={p.erro !== undefined}
        aria-describedby={p.erro === undefined ? undefined : "destino-url-erro"}
        onChange={(e) => p.aoMudar(e.target.value)}
      />
      {p.erro !== undefined && (
        <p id="destino-url-erro" role="alert" className="text-sm text-destructive">
          {p.erro}
        </p>
      )}
    </div>
  );
}

function Eventos(p: { marcados: EventoWebhook[]; aoMudar: (v: EventoWebhook[]) => void }) {
  const alternar = (e: EventoWebhook, ligado: boolean) =>
    p.aoMudar(ligado ? [...p.marcados, e] : p.marcados.filter((m) => m !== e));
  return (
    <fieldset className="space-y-1.5">
      <legend className="text-sm font-medium">Avisar quando</legend>
      {TODOS_OS_EVENTOS.map((e) => (
        <label key={e} className="flex items-center gap-2 text-sm">
          <input
            type="checkbox"
            checked={p.marcados.includes(e)}
            onChange={(ev) => alternar(e, ev.target.checked)}
          />
          {EVENTOS[e]}
        </label>
      ))}
      {p.marcados.length === 0 && (
        <p className="text-sm text-atencao">Marque ao menos um evento.</p>
      )}
    </fieldset>
  );
}
