import { useState, type FormEvent, type ReactNode } from "react";

import { ErroDaApi } from "@/api/erro";
import { Button } from "@/ui/button";
import { Input } from "@/ui/input";

import {
  useAreas,
  useCriarPasta,
  useEquipe,
  type NovaPasta,
} from "../api/clientes";
import { useGrupos } from "../api/grupos";
import { SELECAO } from "./filtros-da-carteira";
import { Icone } from "./icones";

type CampoComErro =
  | "nome"
  | "area"
  | "cpfCnpj"
  | "nascimento"
  | "responsavel"
  | "geral";

// o 422 diz no título qual campo falhou (api/internal/controladoria/criar.go:30-40)
export function campoDoErro(titulo: string): CampoComErro {
  if (titulo.startsWith("Nome")) return "nome";
  if (titulo.startsWith("Área")) return "area";
  if (titulo.startsWith("CPF")) return "cpfCnpj";
  if (titulo.startsWith("Data")) return "nascimento";
  if (titulo.startsWith("Responsável")) return "responsavel";
  return "geral";
}

function lerFormulario(dados: FormData): NovaPasta {
  const texto = (nome: string) => {
    const valor = String(dados.get(nome) ?? "").trim();
    return valor === "" ? undefined : valor;
  };
  return {
    nome: texto("nome") ?? "",
    area: String(dados.get("area") ?? ""),
    cpfCnpj: texto("cpfCnpj"),
    telefone: texto("telefone"),
    email: texto("email"),
    nascimento: texto("nascimento"),
    numeroContrato: texto("numeroContrato"),
    advogadoId: texto("advogadoId"),
    estagiarioId: texto("estagiarioId"),
    grupoId: texto("grupoId"),
  };
}

type Mensagem = (campo: CampoComErro) => string | undefined;

// criada, a tela abre a pasta nova (spec 071, cenário 8; NewClientePastaModal.tsx:68)
function useEnvio(aoCriar: (id: string) => void) {
  const [chave] = useState(() => crypto.randomUUID());
  const [erro, setErro] = useState<{ campo: CampoComErro; texto: string }>();
  const criar = useCriarPasta();
  const falhou = (e: Error) => {
    const titulo =
      e instanceof ErroDaApi && e.status === 422 ? e.titulo : undefined;
    setErro(
      titulo === undefined
        ? {
            campo: "geral",
            texto:
              "Não foi possível cadastrar o cliente. Confira a conexão e tente de novo.",
          }
        : { campo: campoDoErro(titulo), texto: titulo },
    );
  };
  const enviar = (evento: FormEvent<HTMLFormElement>) => {
    evento.preventDefault();
    const dados = new FormData(evento.currentTarget);
    const pasta = lerFormulario(dados);
    if (pasta.nome === "")
      return setErro({ campo: "nome", texto: "Nome do cliente é obrigatório" });
    if (dados.get("area") === "")
      return setErro({ campo: "area", texto: "Selecione a área jurídica" });
    setErro(undefined);
    criar.mutate(
      { pasta, chave },
      { onSuccess: (nova) => aoCriar(nova.id), onError: falhou },
    );
  };
  const msg: Mensagem = (campo) =>
    erro?.campo === campo ? erro.texto : undefined;
  return { enviar, msg, pendente: criar.isPending };
}

interface PropsDaNovaPasta {
  aoFechar: () => void;
  aoCriar: (id: string) => void;
  // a pasta escolhida na barra já vem marcada (spec 092)
  grupo?: string;
}

export function NovaPastaDoCliente({
  aoFechar,
  aoCriar,
  grupo,
}: PropsDaNovaPasta) {
  const { enviar, msg, pendente } = useEnvio(aoCriar);
  return (
    <div className="fixed inset-0 z-50 grid place-items-center bg-black/40 p-4">
      <form
        role="dialog"
        aria-modal="true"
        aria-labelledby="titulo-nova-pasta"
        noValidate
        onSubmit={enviar}
        className="max-h-full w-full max-w-lg space-y-4 overflow-y-auto rounded-xl border bg-card p-5 shadow-lg"
      >
        <h2
          id="titulo-nova-pasta"
          className="flex items-center gap-2 font-semibold"
        >
          <Icone nome="pessoas" classe="size-5 text-primary" /> Novo cliente
        </h2>
        <DadosDoCliente msg={msg} />
        <PastaDoCliente grupo={grupo} />
        <AreaEResponsaveis msg={msg} />
        {msg("geral") !== undefined && (
          <p role="alert" className="text-sm text-destructive">
            {msg("geral")}
          </p>
        )}
        <div className="flex justify-end gap-2 pt-2">
          <Button variante="contorno" onClick={aoFechar}>
            Cancelar
          </Button>
          <Button type="submit" disabled={pendente}>
            <Icone nome="mais" /> Cadastrar cliente
          </Button>
        </div>
      </form>
    </div>
  );
}

function DadosDoCliente({ msg }: { msg: Mensagem }) {
  return (
    <>
      <Campo rotulo="Nome completo *" erro={msg("nome")}>
        <Input name="nome" aria-invalid={msg("nome") !== undefined} />
      </Campo>
      <div className="grid grid-cols-2 gap-4">
        <Campo rotulo="CPF/CNPJ" erro={msg("cpfCnpj")}>
          <Input name="cpfCnpj" aria-invalid={msg("cpfCnpj") !== undefined} />
        </Campo>
        <Campo rotulo="Telefone">
          <Input name="telefone" type="tel" />
        </Campo>
        <Campo rotulo="Data de nascimento" erro={msg("nascimento")}>
          <Input
            name="nascimento"
            type="date"
            aria-invalid={msg("nascimento") !== undefined}
          />
        </Campo>
        <Campo rotulo="Email">
          <Input name="email" type="email" />
        </Campo>
        <Campo rotulo="Número do contrato">
          <Input name="numeroContrato" />
        </Campo>
      </div>
    </>
  );
}

// opcional: sem pasta o cliente fica só em "Todos os clientes"
function PastaDoCliente({ grupo }: { grupo: string | undefined }) {
  const grupos = useGrupos();
  // controlado: as pastas chegam depois e a escolhida da barra continua marcada
  const [valor, setValor] = useState(grupo ?? "");
  return (
    <Campo rotulo="Pasta">
      <select
        name="grupoId"
        value={valor}
        onChange={(e) => setValor(e.target.value)}
        className={SELECAO}
      >
        <option value="">
          {grupos.isError ? "Pastas indisponíveis" : "Sem pasta"}
        </option>
        {(grupos.data ?? []).map((g) => (
          <option key={g.id} value={g.id}>
            {g.nome}
          </option>
        ))}
      </select>
    </Campo>
  );
}

function AreaEResponsaveis({ msg }: { msg: Mensagem }) {
  const [equipe, areas] = [useEquipe().data ?? [], useAreas().data ?? []];
  return (
    <>
      <Campo rotulo="Área jurídica *" erro={msg("area")}>
        <select
          name="area"
          defaultValue=""
          className={SELECAO}
          aria-invalid={msg("area") !== undefined}
        >
          <option value="">Selecionar...</option>
          {areas.map((a) => (
            <option key={a.id} value={a.chave}>
              {a.rotulo}
            </option>
          ))}
        </select>
      </Campo>
      <div className="grid grid-cols-2 gap-4">
        {(["advogadoId", "estagiarioId"] as const).map((nome) => (
          <Campo
            key={nome}
            rotulo={
              nome === "advogadoId"
                ? "Advogado responsável"
                : "Estagiário responsável"
            }
            erro={nome === "advogadoId" ? msg("responsavel") : undefined}
          >
            <select name={nome} defaultValue="" className={SELECAO}>
              <option value="">Selecionar...</option>
              {equipe.map((p) => (
                <option key={p.id} value={p.id}>
                  {p.nome}
                </option>
              ))}
            </select>
          </Campo>
        ))}
      </div>
    </>
  );
}

function Campo({
  rotulo,
  erro,
  children,
}: {
  rotulo: string;
  erro?: string;
  children: ReactNode;
}) {
  return (
    <div className="space-y-1.5">
      <label className="block space-y-1.5">
        <span className="text-xs text-muted-foreground">{rotulo}</span>
        {children}
      </label>
      {erro !== undefined && (
        <p role="alert" className="text-xs text-destructive">
          {erro}
        </p>
      )}
    </div>
  );
}
