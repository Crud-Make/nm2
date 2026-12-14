import { useState, type ReactNode } from "react";

import { Button } from "@/ui/button";
import { Input } from "@/ui/input";
import { Label } from "@/ui/label";

import { useEquipe, useTiposDeAudiencia } from "../api/audiencias";
import { useEnvio, type Campo } from "./envio-da-audiencia";
import { SeletorDeCliente } from "./seletor-de-cliente";

const SELETOR =
  "h-10 w-full rounded-lg border border-input bg-card px-3 text-sm aria-invalid:border-destructive";

type ErroDe = (campo: Campo) => string | undefined;

function Campo(p: { id: string; rotulo: string; erro?: string; children: ReactNode }) {
  return (
    <div className="space-y-1.5">
      <Label htmlFor={p.id} className="text-xs text-muted-foreground">
        {p.rotulo}
      </Label>
      {p.children}
      {p.erro !== undefined && <p className="text-xs text-destructive">{p.erro}</p>}
    </div>
  );
}

function Opcoes({ opcoes }: { opcoes: [string, string][] }) {
  return (
    <>
      <option value="">Selecionar...</option>
      {opcoes.map(([valor, rotulo]) => (
        <option key={valor} value={valor}>
          {rotulo}
        </option>
      ))}
    </>
  );
}

function TipoEData({ erroDe }: { erroDe: ErroDe }) {
  const { data: tipos = [] } = useTiposDeAudiencia();
  return (
    <>
      <Campo id="tipo" rotulo="Tipo de audiência *" erro={erroDe("tipo")}>
        <select
          id="tipo"
          name="tipo"
          className={SELETOR}
          defaultValue=""
          aria-invalid={erroDe("tipo") !== undefined}
        >
          <Opcoes opcoes={tipos.map((t): [string, string] => [t.chave, t.rotulo])} />
        </select>
      </Campo>
      <div className="grid grid-cols-2 gap-4">
        <Campo id="data" rotulo="Data *" erro={erroDe("data")}>
          <Input id="data" name="data" type="date" aria-invalid={erroDe("data") !== undefined} />
        </Campo>
        <Campo id="hora" rotulo="Hora *">
          <Input id="hora" name="hora" type="time" aria-invalid={erroDe("data") !== undefined} />
        </Campo>
      </div>
    </>
  );
}

function Equipe({ erroDe }: { erroDe: ErroDe }) {
  const equipe = useEquipe();
  const opcoes = (equipe.data ?? []).map((u): [string, string] => [u.id, u.nome]);
  return (
    <div className="grid grid-cols-2 gap-4">
      <Campo id="advogadoId" rotulo="Advogado responsável" erro={erroDe("responsavel")}>
        <select id="advogadoId" name="advogadoId" className={SELETOR} defaultValue="">
          <Opcoes opcoes={opcoes} />
        </select>
      </Campo>
      <Campo id="colaboradorId" rotulo="Colaborador de preparação">
        <select id="colaboradorId" name="colaboradorId" className={SELETOR} defaultValue="">
          <Opcoes opcoes={opcoes} />
        </select>
      </Campo>
    </div>
  );
}

function Lugar() {
  return (
    <>
      <Campo id="local" rotulo="Local (audiência presencial)">
        <Input id="local" name="local" maxLength={300} placeholder="Ex: Fórum Central, sala 4" />
      </Campo>
      <Campo id="link" rotulo="Link (audiência virtual)">
        <Input id="link" name="link" maxLength={500} placeholder="https://..." />
      </Campo>
    </>
  );
}

function Rodape(p: { erro?: string; enviando: boolean; aoFechar: () => void }) {
  return (
    <>
      {p.erro !== undefined && (
        <p role="alert" className="text-sm text-destructive">
          {p.erro}
        </p>
      )}
      <div className="flex justify-end gap-2 pt-2">
        <Button variante="contorno" onClick={p.aoFechar}>
          Cancelar
        </Button>
        <Button type="submit" disabled={p.enviando}>
          {p.enviando ? "Cadastrando..." : "Cadastrar Audiência"}
        </Button>
      </div>
    </>
  );
}

function Fundo(p: { aoFechar: () => void; children: ReactNode }) {
  return (
    <div
      className="fixed inset-0 z-50 flex items-center justify-center bg-black/40 p-4"
      onKeyDown={(e) => e.key === "Escape" && p.aoFechar()}
    >
      {p.children}
    </div>
  );
}

function ClienteEProcesso(p: {
  erroDe: ErroDe;
  cliente?: { id: string; nome: string };
  aoEscolher: (c?: { id: string; nome: string }) => void;
}) {
  return (
    <>
      <Campo id="cliente" rotulo="Cliente *" erro={p.erroDe("cliente")}>
        <SeletorDeCliente
          escolhido={p.cliente}
          aoEscolher={p.aoEscolher}
          erro={p.erroDe("cliente")}
        />
      </Campo>
      <Campo
        id="numeroProcesso"
        rotulo="Número do processo (se souber, opcional)"
        erro={p.erroDe("processo")}
      >
        <Input
          id="numeroProcesso"
          name="numeroProcesso"
          maxLength={40}
          placeholder="Ex: 0001234-56.2026.5.05.0001"
        />
      </Campo>
    </>
  );
}

export function NovaAudiencia(p: { aoFechar: () => void; aoCadastrar: () => void }) {
  const [cliente, setCliente] = useState<{ id: string; nome: string }>();
  const { enviar, erroDe, enviando } = useEnvio(cliente?.id, p.aoCadastrar);
  return (
    <Fundo aoFechar={p.aoFechar}>
      <form
        role="dialog"
        aria-modal="true"
        aria-labelledby="titulo-nova-audiencia"
        noValidate
        onSubmit={enviar}
        className="max-h-[85vh] w-full max-w-md space-y-4 overflow-y-auto rounded-lg border bg-card p-6 shadow-flutuante"
      >
        <h2 id="titulo-nova-audiencia" className="text-lg font-semibold">
          Nova Audiência
        </h2>
        <ClienteEProcesso erroDe={erroDe} cliente={cliente} aoEscolher={setCliente} />
        <TipoEData erroDe={erroDe} />
        <Equipe erroDe={erroDe} />
        <Lugar />
        <Rodape erro={erroDe("geral")} enviando={enviando} aoFechar={p.aoFechar} />
      </form>
    </Fundo>
  );
}
