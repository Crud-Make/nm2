import { useState, type ReactNode } from "react";

import { Button } from "@/ui/button";
import { Input } from "@/ui/input";

import { useEquipe, useTiposDeAudiencia } from "../api/audiencias";
import { Campo, Opcoes, SELETOR, Secao, type ErroDe } from "./campos-da-nova-audiencia";
import { useEnvio } from "./envio-da-audiencia";
import { SeletorDeCliente } from "./seletor-de-cliente";

function DataEHora({ erroDe, dataHora }: { erroDe: ErroDe; dataHora?: string }) {
  const [data = "", hora = ""] = dataHora?.split("T") ?? [];
  return (
    <div className="grid grid-cols-2 gap-4">
      <Campo id="data" rotulo="Data *" erro={erroDe("data")}>
        <Input
          id="data"
          name="data"
          type="date"
          defaultValue={data}
          aria-invalid={erroDe("data") !== undefined}
        />
      </Campo>
      <Campo id="hora" rotulo="Hora *">
        <Input
          id="hora"
          name="hora"
          type="time"
          defaultValue={hora}
          aria-invalid={erroDe("data") !== undefined}
        />
      </Campo>
    </div>
  );
}

function Audiencia({ erroDe, dataHora }: { erroDe: ErroDe; dataHora?: string }) {
  const { data: tipos = [] } = useTiposDeAudiencia();
  return (
    <Secao titulo="Audiência">
      <Campo id="titulo" rotulo="Título (opcional)" erro={erroDe("titulo")}>
        <Input
          id="titulo"
          name="titulo"
          maxLength={200}
          placeholder="Ex: Instrução com as duas testemunhas"
        />
      </Campo>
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
      <DataEHora erroDe={erroDe} dataHora={dataHora} />
    </Secao>
  );
}

function Equipe({ erroDe }: { erroDe: ErroDe }) {
  const equipe = useEquipe();
  const opcoes = (equipe.data ?? []).map((u): [string, string] => [u.id, u.nome]);
  return (
    <Secao titulo="Responsáveis">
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
    </Secao>
  );
}

function Onde() {
  return (
    <Secao titulo="Onde">
      <Campo id="link" rotulo="Link da sala (por vídeo)">
        <Input id="link" name="link" maxLength={500} placeholder="https://..." />
      </Campo>
      <Campo id="local" rotulo="Local (presencial)">
        <Input id="local" name="local" maxLength={300} placeholder="Ex: Fórum Central, sala 4" />
      </Campo>
    </Secao>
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
          {p.enviando ? "Cadastrando..." : "Cadastrar audiência"}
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
    <Secao titulo="Cliente e processo">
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
    </Secao>
  );
}

interface Props {
  aoFechar: () => void;
  aoCadastrar: () => void;
  // aaaa-mm-ddThh:mm em Brasília, vindo do horário clicado na agenda
  dataHoraInicial?: string;
}

export function NovaAudiencia(p: Props) {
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
        className="agenda-audiencias max-h-[90vh] w-full max-w-xl space-y-4 overflow-y-auto rounded-lg border bg-card p-6 shadow-flutuante"
      >
        <h2 id="titulo-nova-audiencia" className="text-lg font-semibold">
          Nova audiência
        </h2>
        <Audiencia erroDe={erroDe} dataHora={p.dataHoraInicial} />
        <ClienteEProcesso erroDe={erroDe} cliente={cliente} aoEscolher={setCliente} />
        <Onde />
        <Equipe erroDe={erroDe} />
        <Rodape erro={erroDe("geral")} enviando={enviando} aoFechar={p.aoFechar} />
      </form>
    </Fundo>
  );
}
