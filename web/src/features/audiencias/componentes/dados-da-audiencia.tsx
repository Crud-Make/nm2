import { useState, type ReactNode } from "react";

import { Button } from "@/ui/button";
import { ErroDaApi } from "@/api/erro";
import { Input } from "@/ui/input";

import { useEditarAudiencia, useEquipe, type EdicaoDaAudiencia } from "../api/audiencias";
import { diaDe, fimDe, horaDe, paraIso } from "../datas";
import { STATUS, type AudienciaDetalhe } from "../rotulos";
import { useInicioETermino } from "./horario-da-audiencia";
import { Icone } from "./icones";

const ROTULO = "text-[11px] tracking-wide text-muted-foreground uppercase";
const SELETOR = "h-8 w-full rounded-md border border-input bg-card px-2 text-sm";

type Gravar = (edicao: EdicaoDaAudiencia, sucesso?: string) => void;

function Rotulado(p: { rotulo: string; className?: string; children: ReactNode }) {
  return (
    <label className={`space-y-1.5 ${p.className ?? ""}`}>
      <span className={`block ${ROTULO}`}>{p.rotulo}</span>
      {p.children}
    </label>
  );
}

function Responsavel(p: { campo: "advogadoId" | "colaboradorId"; id?: string; gravar: Gravar }) {
  const equipe = useEquipe();
  return (
    <select
      className={SELETOR}
      value={p.id ?? ""}
      onChange={(e) => p.gravar({ [p.campo]: e.target.value === "" ? null : e.target.value })}
    >
      <option value="">—</option>
      {(equipe.data ?? []).map((u) => (
        <option key={u.id} value={u.id}>
          {u.nome}
        </option>
      ))}
    </select>
  );
}

// status, advogado e colaborador gravam ao escolher (spec 033, cenário 12)
function StatusEEquipe({ a, gravar }: { a: AudienciaDetalhe; gravar: Gravar }) {
  const escolher = (valor: string) => {
    const status = Object.keys(STATUS).find((s): s is keyof typeof STATUS => s === valor);
    if (status !== undefined) gravar({ status });
  };
  return (
    <>
      <Rotulado rotulo="Status">
        <select className={SELETOR} value={a.status} onChange={(e) => escolher(e.target.value)}>
          {Object.entries(STATUS).map(([valor, rotulo]) => (
            <option key={valor} value={valor}>
              {rotulo}
            </option>
          ))}
        </select>
      </Rotulado>
      <Rotulado rotulo="Advogado responsável">
        <Responsavel campo="advogadoId" id={a.advogado?.id} gravar={gravar} />
      </Rotulado>
      <Rotulado rotulo="Colaborador de preparação">
        <Responsavel campo="colaboradorId" id={a.colaborador?.id} gravar={gravar} />
      </Rotulado>
    </>
  );
}

function Link({ valor, aoMudar }: { valor: string; aoMudar: (v: string) => void }) {
  return (
    <Rotulado rotulo="Link (audiência virtual)" className="sm:col-span-2">
      <span className="flex gap-2">
        <Input
          name="link"
          value={valor}
          onChange={(e) => aoMudar(e.target.value)}
          placeholder="https://..."
          className="h-8"
        />
        {valor.trim() !== "" && (
          <a
            href={valor}
            target="_blank"
            rel="noopener noreferrer"
            aria-label="Abrir o link"
            className="flex h-8 w-8 shrink-0 items-center justify-center rounded-md border"
          >
            <Icone nome="externo" className="h-3.5 w-3.5" />
          </a>
        )}
      </span>
    </Rotulado>
  );
}

function Campo(p: {
  rotulo: string;
  nome: string;
  tipo?: string;
  valor: string;
  aoMudar: (v: string) => void;
  className?: string;
  placeholder?: string;
}) {
  return (
    <Rotulado rotulo={p.rotulo} className={p.className}>
      <Input
        type={p.tipo}
        name={p.nome}
        value={p.valor}
        placeholder={p.placeholder}
        className="h-8"
        onChange={(e) => p.aoMudar(e.target.value)}
      />
    </Rotulado>
  );
}

const FIM_INVALIDO = "Término previsto deve ser depois do início e em até 12 horas";

function Erro({ texto }: { texto?: string }) {
  if (texto === undefined) return null;
  return <p className="text-xs text-destructive sm:col-span-2 lg:col-span-4">{texto}</p>;
}

// título, data, início, término, local e link só gravam no "Salvar" (spec 033, cenário 12; spec 081)
function useCamposDoHorario(a: AudienciaDetalhe) {
  const [titulo, setTitulo] = useState(a.titulo ?? "");
  const [data, setData] = useState(diaDe(a.dataHora));
  const h = useInicioETermino(horaDe(a.dataHora), horaDe(fimDe(a)));
  const [hora, setHora, fim, setFim] = [h.inicio, h.mudarInicio, h.termino, h.mudarTermino];
  const [local, setLocal] = useState(a.local ?? "");
  const [link, setLink] = useState(a.link ?? "");
  const edicao = (): EdicaoDaAudiencia => ({
    titulo: titulo.trim() || null,
    dataHora: paraIso(data, hora),
    dataHoraFim: fim === "" ? null : paraIso(data, fim),
    local: local.trim() || null,
    link: link.trim() || null,
  });
  return {
    titulo,
    setTitulo,
    data,
    setData,
    hora,
    setHora,
    fim,
    setFim,
    local,
    setLocal,
    link,
    setLink,
    edicao,
  };
}

type CamposDoHorario = ReturnType<typeof useCamposDoHorario>;

function Horario({ c, erroFim }: { c: CamposDoHorario; erroFim?: string }) {
  return (
    <>
      <Campo rotulo="Data" nome="data" tipo="date" valor={c.data} aoMudar={c.setData} />
      <div className="grid grid-cols-2 gap-2">
        <Campo rotulo="Início" nome="hora" tipo="time" valor={c.hora} aoMudar={c.setHora} />
        <Campo
          rotulo="Término previsto"
          nome="horaFim"
          tipo="time"
          valor={c.fim}
          aoMudar={c.setFim}
        />
      </div>
      <Erro texto={erroFim} />
    </>
  );
}

function DataELugar(p: {
  a: AudienciaDetalhe;
  gravar: Gravar;
  salvando: boolean;
  erroFim?: string;
}) {
  const c = useCamposDoHorario(p.a);
  return (
    <>
      <Campo
        rotulo="Título"
        nome="titulo"
        valor={c.titulo}
        aoMudar={c.setTitulo}
        className="sm:col-span-2 lg:col-span-4"
        placeholder="Ex: Instrução com as duas testemunhas"
      />
      <Horario c={c} erroFim={p.erroFim} />
      <Campo
        rotulo="Local"
        nome="local"
        valor={c.local}
        aoMudar={c.setLocal}
        className="sm:col-span-2"
        placeholder="Ex: Fórum Central, sala 4"
      />
      <Link valor={c.link} aoMudar={c.setLink} />
      <div className="flex items-end sm:col-span-2">
        <Button
          variante="contorno"
          className="h-8"
          onClick={() => p.gravar(c.edicao(), "Dados atualizados.")}
          disabled={p.salvando || c.data === "" || c.hora === ""}
        >
          Salvar título, horário e local
        </Button>
      </div>
    </>
  );
}

export function DadosDaAudiencia({ a }: { a: AudienciaDetalhe }) {
  const editar = useEditarAudiencia(a.id);
  const [aviso, setAviso] = useState<string>();
  const [erroFim, setErroFim] = useState<string>();
  const gravar: Gravar = (edicao, sucesso) => {
    setAviso(undefined);
    setErroFim(undefined);
    editar.mutate(edicao, {
      onSuccess: () => setAviso(sucesso),
      onError: (falha) =>
        falha instanceof ErroDaApi && falha.titulo === FIM_INVALIDO
          ? setErroFim(FIM_INVALIDO)
          : setAviso("Não foi possível salvar. Tente de novo."),
    });
  };
  return (
    <section className="grid gap-3 rounded-lg border bg-card p-3 sm:grid-cols-2 lg:grid-cols-4">
      <StatusEEquipe a={a} gravar={gravar} />
      <DataELugar
        key={`${a.titulo ?? ""}|${a.dataHora}|${a.dataHoraFim ?? ""}|${a.local ?? ""}|${a.link ?? ""}`}
        a={a}
        gravar={gravar}
        salvando={editar.isPending}
        erroFim={erroFim}
      />
      {aviso !== undefined && (
        <p role="status" className="text-xs text-muted-foreground sm:col-span-2 lg:col-span-4">
          {aviso}
        </p>
      )}
    </section>
  );
}
