import { useState, type FormEvent, type ReactNode } from "react";

import { Button } from "@/ui/button";
import { Input } from "@/ui/input";
import { Label } from "@/ui/label";

import { mensagemDoErro } from "../api/registros";
import {
  useCriarTestemunha,
  useEditarTestemunha,
  type FichaDaTestemunha,
  type Testemunha,
} from "../api/testemunhas";
import { FORMAS, type FormaParticipacao } from "../rotulos";

const CAIXA =
  "w-full rounded-lg border border-input bg-card px-3 py-2 text-sm aria-invalid:border-destructive";

function Campo(p: { id: string; rotulo: string; largo?: boolean; children: ReactNode }) {
  return (
    <div className={p.largo === true ? "col-span-2 space-y-1.5" : "space-y-1.5"}>
      <Label htmlFor={p.id} className="text-xs text-muted-foreground">
        {p.rotulo}
      </Label>
      {p.children}
    </div>
  );
}

function texto(dados: FormData, campo: string): string | null {
  const valor = dados.get(campo);
  return typeof valor === "string" && valor.trim() !== "" ? valor.trim() : null;
}

function ehForma(valor: string): valor is FormaParticipacao {
  return valor in FORMAS;
}

function forma(valor: string | null): FormaParticipacao | null {
  return valor !== null && ehForma(valor) ? valor : null;
}

function lerFicha(dados: FormData): FichaDaTestemunha {
  return {
    nome: texto(dados, "nome") ?? "",
    cpf: texto(dados, "cpf"),
    telefone: texto(dados, "telefone"),
    endereco: texto(dados, "endereco"),
    email: texto(dados, "email"),
    relacaoComCliente: texto(dados, "relacaoComCliente"),
    oQueConhece: texto(dados, "oQueConhece"),
    disponibilidade: texto(dados, "disponibilidade"),
    formaParticipacao: forma(texto(dados, "formaParticipacao")),
    observacoes: texto(dados, "observacoes"),
  };
}

type CampoDeTexto = {
  nome: Exclude<
    keyof Testemunha,
    "id" | "audienciaId" | "status" | "criadoEm" | "formaParticipacao"
  >;
  rotulo: string;
  max: number;
  largo?: boolean;
  dica?: string;
  linhas?: string;
};

const ANTES_DA_FORMA: CampoDeTexto[] = [
  { nome: "cpf", rotulo: "CPF", max: 20 },
  { nome: "telefone", rotulo: "Telefone", max: 30, dica: "(00) 00000-0000" },
  { nome: "endereco", rotulo: "Endereço", max: 300, largo: true },
  { nome: "email", rotulo: "E-mail", max: 200, largo: true },
  {
    nome: "relacaoComCliente",
    rotulo: "Relação com o cliente",
    max: 300,
    largo: true,
    dica: "Ex: vizinho, ex-colega de trabalho...",
  },
  {
    nome: "oQueConhece",
    rotulo: "O que conhece do caso",
    max: 2000,
    largo: true,
    linhas: "min-h-[70px]",
  },
  { nome: "disponibilidade", rotulo: "Disponibilidade", max: 300, dica: "Ex: manhãs, após 18h..." },
];

const OBSERVACOES: CampoDeTexto = {
  nome: "observacoes",
  rotulo: "Observações",
  max: 2000,
  largo: true,
  linhas: "min-h-[60px]",
};

function Texto({ c, t }: { c: CampoDeTexto; t?: Testemunha }) {
  const comum = { id: c.nome, name: c.nome, maxLength: c.max, defaultValue: t?.[c.nome] };
  return (
    <Campo id={c.nome} rotulo={c.rotulo} largo={c.largo}>
      {c.linhas === undefined ? (
        <Input {...comum} placeholder={c.dica} />
      ) : (
        <textarea {...comum} className={`${CAIXA} ${c.linhas}`} />
      )}
    </Campo>
  );
}

function Forma({ t }: { t?: Testemunha }) {
  return (
    <Campo id="formaParticipacao" rotulo="Forma de participação">
      <select
        id="formaParticipacao"
        name="formaParticipacao"
        defaultValue={t?.formaParticipacao ?? ""}
        className={`${CAIXA} h-10`}
      >
        <option value="">Selecionar...</option>
        {Object.entries(FORMAS).map(([valor, rotulo]) => (
          <option key={valor} value={valor}>
            {rotulo}
          </option>
        ))}
      </select>
    </Campo>
  );
}

function Campos({ t, erroNome }: { t?: Testemunha; erroNome?: string }) {
  return (
    <div className="grid grid-cols-2 gap-4">
      <Campo id="nome" rotulo="Nome *" largo>
        <Input
          id="nome"
          name="nome"
          maxLength={200}
          defaultValue={t?.nome}
          placeholder="Nome completo"
          aria-invalid={erroNome !== undefined}
        />
        {erroNome !== undefined && <p className="text-xs text-destructive">{erroNome}</p>}
      </Campo>
      {ANTES_DA_FORMA.map((c) => (
        <Texto key={c.nome} c={c} t={t} />
      ))}
      <Forma t={t} />
      <Texto c={OBSERVACOES} t={t} />
    </div>
  );
}

function useSalvar(audienciaId: string, t: Testemunha | undefined, aoSalvar: () => void) {
  const criar = useCriarTestemunha(audienciaId);
  const editar = useEditarTestemunha(audienciaId);
  const [erroNome, setErroNome] = useState<string>();
  const [erro, setErro] = useState<string>();
  const enviar = (e: FormEvent<HTMLFormElement>) => {
    e.preventDefault();
    const ficha = lerFicha(new FormData(e.currentTarget));
    if (ficha.nome === "") return setErroNome("Informe o nome da testemunha");
    setErroNome(undefined);
    setErro(undefined);
    const opcoes = {
      onSuccess: aoSalvar,
      onError: (x: unknown) => setErro(mensagemDoErro(x, "Erro ao salvar testemunha.")),
    };
    if (t === undefined) criar.mutate(ficha, opcoes);
    else editar.mutate({ id: t.id, edicao: ficha }, opcoes);
  };
  return { enviar, erroNome, erro, enviando: criar.isPending || editar.isPending };
}

function Rodape(p: { erro?: string; enviando: boolean; editando: boolean; aoFechar: () => void }) {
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
          {p.enviando ? "Salvando..." : p.editando ? "Salvar" : "Cadastrar"}
        </Button>
      </div>
    </>
  );
}

export function NovaTestemunha(p: {
  audienciaId: string;
  testemunha?: Testemunha;
  aoFechar: () => void;
}) {
  const editando = p.testemunha !== undefined;
  const { enviar, erroNome, erro, enviando } = useSalvar(p.audienciaId, p.testemunha, p.aoFechar);
  return (
    <div
      className="fixed inset-0 z-50 flex items-center justify-center bg-black/40 p-4"
      onKeyDown={(e) => e.key === "Escape" && p.aoFechar()}
    >
      <form
        role="dialog"
        aria-modal="true"
        aria-labelledby="titulo-testemunha"
        noValidate
        onSubmit={enviar}
        className="max-h-[85vh] w-full max-w-lg space-y-4 overflow-y-auto rounded-lg border bg-card p-6 shadow-flutuante"
      >
        <h2 id="titulo-testemunha" className="text-lg font-semibold">
          {editando ? "Editar Testemunha" : "Nova Testemunha"}
        </h2>
        <Campos t={p.testemunha} erroNome={erroNome} />
        <Rodape erro={erro} enviando={enviando} editando={editando} aoFechar={p.aoFechar} />
      </form>
    </div>
  );
}
