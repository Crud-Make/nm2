import { useState, type FormEvent } from "react";

import { ehStatus } from "@/api/erro";
import { Button } from "@/ui/button";

import {
  useEscritasDeCampo,
  type Campo,
  type ConfigCampo,
  type DonoCampo,
  type TipoCampo,
} from "../../api/campos";
import type { Espaco, Lista } from "../../api/tipos";
import { ErroPerto, mensagemDoErro } from "../erro-perto";
import { ApagarCampo } from "./apagar-campo";
import { ConfigDoTipo } from "./config-do-tipo";
import {
  ROTULO_DO_TIPO_CAMPO,
  TIPOS_CAMPO,
  chaveDoDono,
  configDoTipo,
  niveisDaArvore,
  rotuloDoDono,
  type NoDaArvore,
} from "./config";

const CAMPO = "h-8 rounded-md border border-input bg-card px-2 text-[13px] font-normal";

interface Rascunho {
  nome: string;
  descricao: string;
  obrigatorio: boolean;
  tipo: TipoCampo;
  dono: DonoCampo;
  config: ConfigCampo;
}

interface Props {
  // sem campo, cria um novo
  campo?: Campo;
  // "Criar campo nesta lista" já vem com o nível escolhido
  donoFixo?: DonoCampo;
  espacos: readonly Espaco[];
  aoFechar: () => void;
}

function inicial(campo: Campo | undefined, donoFixo: DonoCampo | undefined): Rascunho {
  if (campo !== undefined) {
    const { nome, obrigatorio, tipo, dono, config } = campo;
    return { nome, obrigatorio, tipo, dono, config, descricao: campo.descricao ?? "" };
  }
  const dono = donoFixo ?? { tipo: "escritorio" };
  return { nome: "", descricao: "", obrigatorio: false, tipo: "texto", dono, config: {} };
}

function todasAsListas(espacos: readonly Espaco[]): Lista[] {
  return espacos.flatMap((e) => [...e.pastas.flatMap((p) => p.listas), ...e.listas]);
}

function useGravar(p: Props, r: Rascunho) {
  const escritas = useEscritasDeCampo();
  const gravar = (evento: FormEvent<HTMLFormElement>) => {
    evento.preventDefault();
    const nome = r.nome.trim();
    if (nome === "") return;
    const config = configDoTipo(r.tipo, r.config);
    const comConfig = config === undefined ? {} : { config };
    const descricao = r.descricao.trim();
    if (p.campo === undefined) {
      const comDescricao = descricao === "" ? {} : { descricao };
      const corpo = { nome, tipo: r.tipo, obrigatorio: r.obrigatorio, dono: r.dono };
      escritas.criar.mutate({ ...corpo, ...comConfig, ...comDescricao }, { onSuccess: p.aoFechar });
      return;
    }
    const corpo = { id: p.campo.id, nome, obrigatorio: r.obrigatorio };
    const edicao = { ...corpo, ...comConfig, descricao: descricao === "" ? null : descricao };
    escritas.editar.mutate(edicao, { onSuccess: p.aoFechar });
  };
  const erro = escritas.criar.error ?? escritas.editar.error;
  const ocupado = escritas.criar.isPending || escritas.editar.isPending;
  return { gravar, erro, ocupado };
}

// nome, descrição, obrigatório e a configuração do tipo; o tipo só se escolhe ao criar
export function EditorDoCampo(p: Props) {
  const [r, setR] = useState(() => inicial(p.campo, p.donoFixo));
  const mudar = (parte: Partial<Rascunho>) => setR((atual) => ({ ...atual, ...parte }));
  const { gravar, erro, ocupado } = useGravar(p, r);
  const nos = niveisDaArvore(p.espacos);
  // o 422 da fórmula aparece embaixo da expressão
  const erroDaFormula = r.tipo === "formula" && ehStatus(erro, 422);
  return (
    <form
      aria-label={p.campo === undefined ? "Campo novo" : `Editar ${p.campo.nome}`}
      onSubmit={gravar}
      className="flex flex-col gap-3 rounded-lg border p-3"
    >
      <Identificacao r={r} mudar={mudar} />
      {p.campo === undefined ? (
        <TipoENivel r={r} nos={nos} donoFixo={p.donoFixo} mudar={mudar} />
      ) : (
        <p className="text-[13px] text-texto-2">
          {`${ROTULO_DO_TIPO_CAMPO[r.tipo]} · ${rotuloDoDono(r.dono, nos)}`} · o tipo não muda
          depois de criado
        </p>
      )}
      <ConfigDoTipo
        tipo={r.tipo}
        config={r.config}
        campoId={p.campo?.id}
        listas={todasAsListas(p.espacos)}
        erroDaFormula={erroDaFormula ? mensagemDoErro(erro) : undefined}
        aoMudar={(parte) => setR((atual) => ({ ...atual, config: { ...atual.config, ...parte } }))}
      />
      {!erroDaFormula && <ErroPerto texto={mensagemDoErro(erro)} />}
      <Botoes novo={p.campo === undefined} ocupado={ocupado} aoCancelar={p.aoFechar} />
      {p.campo !== undefined && <ApagarCampo campo={p.campo} aoApagar={p.aoFechar} />}
    </form>
  );
}

function Identificacao({ r, mudar }: { r: Rascunho; mudar: (parte: Partial<Rascunho>) => void }) {
  return (
    <>
      <label className="flex flex-col gap-1 text-[13px] font-medium">
        Nome
        <input
          required
          value={r.nome}
          maxLength={100}
          onChange={(e) => mudar({ nome: e.target.value })}
          className={CAMPO}
        />
      </label>
      <label className="flex flex-col gap-1 text-[13px] font-medium">
        Descrição
        <input
          value={r.descricao}
          maxLength={500}
          onChange={(e) => mudar({ descricao: e.target.value })}
          className={CAMPO}
        />
      </label>
      <label className="flex items-center gap-2 text-[13px]">
        <input
          type="checkbox"
          checked={r.obrigatorio}
          onChange={(e) => mudar({ obrigatorio: e.target.checked })}
        />
        Obrigatório ao criar tarefa
      </label>
    </>
  );
}

function TipoENivel(p: {
  r: Rascunho;
  nos: readonly NoDaArvore[];
  donoFixo: DonoCampo | undefined;
  mudar: (parte: Partial<Rascunho>) => void;
}) {
  const trocarTipo = (valor: string) => {
    const tipo = TIPOS_CAMPO.find((t) => t === valor) ?? "texto";
    p.mudar({ tipo, config: configDoTipo(tipo, {}) ?? {} });
  };
  return (
    <div className="flex flex-wrap gap-3">
      <label className="flex flex-col gap-1 text-[13px] font-medium">
        Tipo
        <select value={p.r.tipo} onChange={(e) => trocarTipo(e.target.value)} className={CAMPO}>
          {TIPOS_CAMPO.map((t) => (
            <option key={t} value={t}>
              {ROTULO_DO_TIPO_CAMPO[t]}
            </option>
          ))}
        </select>
      </label>
      {p.donoFixo === undefined && (
        <OndeVale nos={p.nos} dono={p.r.dono} aoMudar={(dono) => p.mudar({ dono })} />
      )}
    </div>
  );
}

function OndeVale(p: {
  nos: readonly NoDaArvore[];
  dono: DonoCampo;
  aoMudar: (dono: DonoCampo) => void;
}) {
  const trocar = (valor: string) => {
    const no = p.nos.find((n) => chaveDoDono(n.dono) === valor);
    if (no !== undefined) p.aoMudar(no.dono);
  };
  return (
    <label className="flex flex-col gap-1 text-[13px] font-medium">
      Onde vale
      <select
        value={chaveDoDono(p.dono)}
        onChange={(e) => trocar(e.target.value)}
        className={CAMPO}
      >
        {p.nos.map((n) => (
          <option key={chaveDoDono(n.dono)} value={chaveDoDono(n.dono)}>
            {n.rotulo}
          </option>
        ))}
      </select>
    </label>
  );
}

function Botoes(p: { novo: boolean; ocupado: boolean; aoCancelar: () => void }) {
  return (
    <div className="flex gap-2">
      <Button type="submit" className="h-8" disabled={p.ocupado}>
        {p.novo ? "Criar campo" : "Gravar campo"}
      </Button>
      <Button variante="contorno" className="h-8" onClick={p.aoCancelar}>
        Cancelar
      </Button>
    </div>
  );
}
