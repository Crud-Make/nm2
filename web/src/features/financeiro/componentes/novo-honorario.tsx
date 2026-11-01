import { useState, type FormEvent } from "react";

import { Button } from "@/ui/button";
import { Input } from "@/ui/input";

import {
  campoDoErro,
  useCriarHonorario,
  type Campo,
  type NovoHonorario as Corpo,
} from "../api/criar-honorario";
import { dinheiro } from "../formatacao";
import { CampoDoForm, EscolhaDoContato, type ContatoEscolhido } from "./escolha-do-contato";

type Forma = Corpo["forma"];
const FORMAS: readonly { valor: Forma; rotulo: string }[] = [
  { valor: "avista", rotulo: "À vista" },
  { valor: "parcelado", rotulo: "Parcelado" },
  { valor: "exito", rotulo: "Êxito" },
];

interface Estado {
  contato: ContatoEscolhido | null;
  descricao: string;
  centavos: number;
  forma: Forma;
  parcelas: string;
  vencimento: string;
  observacao: string;
}
const VAZIO: Estado = {
  contato: null,
  descricao: "",
  centavos: 0,
  forma: "parcelado",
  parcelas: "1",
  vencimento: "",
  observacao: "",
};

function corpoDe(e: Estado, contatoId: string): Corpo {
  const obs = e.observacao.trim();
  return {
    contatoId,
    descricao: e.descricao.trim(),
    valorTotalCentavos: e.centavos,
    forma: e.forma,
    parcelas: e.forma === "parcelado" ? Number(e.parcelas) : undefined,
    primeiroVencimento: e.forma === "exito" ? undefined : e.vencimento,
    observacao: obs === "" ? undefined : obs,
  };
}

// só os dígitos digitados, lidos como centavos: sem float no meio
const centavosDe = (texto: string) => Number(texto.replace(/\D/g, "").slice(0, 15) || "0");

// uma chave por honorário: a nova tentativa a reaproveita; o diálogo fecha no sucesso
export function NovoHonorario({ aoFechar }: { aoFechar: () => void }) {
  const [chave] = useState(() => crypto.randomUUID());
  const [e, setE] = useState<Estado>(VAZIO);
  const criar = useCriarHonorario();
  const erro = criar.isError ? campoDoErro(criar.error) : null;
  const msg = (campo: Campo) => (erro?.campo === campo ? erro.mensagem : undefined);
  const mudar = (parte: Partial<Estado>) => setE((atual) => ({ ...atual, ...parte }));
  const enviar = (evento: FormEvent) => {
    evento.preventDefault();
    if (e.contato !== null)
      criar.mutate({ chave, corpo: corpoDe(e, e.contato.id) }, { onSuccess: aoFechar });
  };

  return (
    <div className="fixed inset-0 z-50 grid place-items-center bg-black/40 p-4">
      <form
        role="dialog"
        aria-modal="true"
        aria-labelledby="titulo-novo-honorario"
        onSubmit={enviar}
        className="flex max-h-full w-full max-w-md flex-col gap-3 overflow-y-auto rounded-lg border bg-background p-4"
      >
        <h2 id="titulo-novo-honorario" className="text-base font-semibold">
          Novo honorário
        </h2>
        <EscolhaDoContato
          contato={e.contato}
          aoEscolher={(c) => mudar({ contato: c })}
          erro={msg("contato")}
        />
        <Campos e={e} mudar={mudar} msg={msg} />
        <Rodape
          erro={erro?.campo === "geral" ? erro.mensagem : undefined}
          enviando={criar.isPending}
          pronto={e.contato !== null && e.centavos > 0}
          aoFechar={aoFechar}
        />
      </form>
    </div>
  );
}

interface CamposProps {
  e: Estado;
  mudar: (parte: Partial<Estado>) => void;
  msg: (campo: Campo) => string | undefined;
}

function Campos({ e, mudar, msg }: CamposProps) {
  return (
    <>
      <CampoDoForm id="nh-descricao" rotulo="Descrição" erro={msg("descricao")}>
        <Input
          id="nh-descricao"
          required
          maxLength={500}
          value={e.descricao}
          onChange={(v) => mudar({ descricao: v.target.value })}
        />
      </CampoDoForm>
      <CampoDoForm id="nh-valor" rotulo="Valor total" erro={msg("valor")}>
        <Input
          id="nh-valor"
          inputMode="numeric"
          value={dinheiro(e.centavos)}
          onChange={(v) => mudar({ centavos: centavosDe(v.target.value) })}
        />
      </CampoDoForm>
      <EscolhaDaForma forma={e.forma} aoEscolher={(forma) => mudar({ forma })} />
      <Prazos e={e} mudar={mudar} msg={msg} />
      <CampoDoForm id="nh-observacao" rotulo="Observação">
        <Input
          id="nh-observacao"
          maxLength={2000}
          value={e.observacao}
          onChange={(v) => mudar({ observacao: v.target.value })}
        />
      </CampoDoForm>
    </>
  );
}

function Prazos({ e, mudar, msg }: CamposProps) {
  if (e.forma === "exito")
    return (
      <p className="text-xs text-muted-foreground">Sem parcelas: o valor só existe se ganhar.</p>
    );
  return (
    <>
      {e.forma === "parcelado" && (
        <CampoDoForm id="nh-parcelas" rotulo="Parcelas" erro={msg("parcelas")}>
          <Input
            id="nh-parcelas"
            type="number"
            min={1}
            max={120}
            required
            value={e.parcelas}
            onChange={(v) => mudar({ parcelas: v.target.value })}
          />
        </CampoDoForm>
      )}
      <CampoDoForm id="nh-vencimento" rotulo="Primeiro vencimento" erro={msg("vencimento")}>
        <Input
          id="nh-vencimento"
          type="date"
          required
          value={e.vencimento}
          onChange={(v) => mudar({ vencimento: v.target.value })}
        />
      </CampoDoForm>
    </>
  );
}

function Rodape(props: {
  erro?: string;
  enviando: boolean;
  pronto: boolean;
  aoFechar: () => void;
}) {
  return (
    <>
      {props.erro !== undefined && (
        <p role="alert" className="text-sm text-destructive">
          {props.erro}
        </p>
      )}
      <div className="flex justify-end gap-2">
        <Button variante="contorno" onClick={props.aoFechar} disabled={props.enviando}>
          Fechar
        </Button>
        <Button type="submit" disabled={props.enviando || !props.pronto}>
          {props.enviando ? "Salvando..." : "Salvar honorário"}
        </Button>
      </div>
    </>
  );
}

function EscolhaDaForma({ forma, aoEscolher }: { forma: Forma; aoEscolher: (f: Forma) => void }) {
  return (
    <fieldset className="flex gap-3 text-sm">
      <legend className="mb-1 text-sm font-medium">Forma</legend>
      {FORMAS.map((f) => (
        <label key={f.valor} className="flex items-center gap-1">
          <input
            type="radio"
            name="forma"
            checked={forma === f.valor}
            onChange={() => aoEscolher(f.valor)}
          />
          {f.rotulo}
        </label>
      ))}
    </fieldset>
  );
}
