import { useState } from "react";

import { Button } from "@/ui/button";

import type { Lote } from "../api/permissoes";
import { AREAS, DIMENSOES, type Area, type Dimensao, type NomeDaDimensao } from "../api/tipos";
import { ESTADOS_DA_DIMENSAO, NOMES_DAS_AREAS, NOMES_DAS_DIMENSOES } from "../formatacao";
import { montarDimensoes, type Edicao, type Edicoes } from "../lote";
import { SeletorDeCliente } from "./seletor-de-cliente";
import { SeletorDeEspaco } from "./seletor-de-espaco";

const ESTADOS: Dimensao["estado"][] = ["identificada", "liberada_admin", "nao_identificada"];

interface Props {
  quantos: number;
  enviando: boolean;
  aoEnviar: (dimensoes: Omit<Lote, "idsExternos" | "versaoPermissoes">) => void;
}

export function PainelDePermissao({ quantos, enviando, aoEnviar }: Props) {
  const [edicoes, setEdicoes] = useState<Edicoes>({});
  const [erro, setErro] = useState<string>();
  const mudar = (nome: NomeDaDimensao, e: Edicao | undefined) =>
    setEdicoes((atual) => ({ ...atual, [nome]: e }));
  const enviar = () => {
    const r = montarDimensoes(edicoes);
    setErro(r.ok ? undefined : r.erro);
    if (r.ok) aoEnviar(r.dimensoes);
  };
  return (
    <div className="space-y-3 border-l-2 border-[#0045d5] pl-3">
      <p className="text-sm">
        Definir as dimensões de {quantos} registro(s). Dimensão não identificada deixa o registro
        visível só para administradores.
      </p>
      {DIMENSOES.map((nome) => (
        <LinhaDaDimensao
          key={nome}
          nome={nome}
          edicao={edicoes[nome]}
          aoMudar={(e) => mudar(nome, e)}
        />
      ))}
      {erro !== undefined && (
        <p role="alert" className="text-sm text-destructive">
          {erro}
        </p>
      )}
      <Button disabled={enviando || quantos === 0} onClick={enviar}>
        {enviando ? "Gravando…" : "Gravar permissões"}
      </Button>
    </div>
  );
}

interface PropsDaLinha {
  nome: NomeDaDimensao;
  edicao: Edicao | undefined;
  aoMudar: (e: Edicao | undefined) => void;
}

function LinhaDaDimensao({ nome, edicao, aoMudar }: PropsDaLinha) {
  const rotulo = NOMES_DAS_DIMENSOES[nome];
  return (
    <fieldset className="flex flex-wrap items-center gap-2 text-sm">
      <legend className="sr-only">{rotulo}</legend>
      <span className="w-16 font-medium">{rotulo}</span>
      <select
        aria-label={`Estado: ${rotulo}`}
        className="h-8 rounded-md border bg-card px-2"
        value={edicao?.estado ?? ""}
        onChange={(e) => {
          const estado = ESTADOS.find((x) => x === e.target.value);
          aoMudar(
            estado === undefined
              ? undefined
              : { valor: "", areas: [], direcao: false, ...edicao, estado },
          );
        }}
      >
        <option value="">Não alterar</option>
        {ESTADOS.map((e) => (
          <option key={e} value={e}>
            {ESTADOS_DA_DIMENSAO[e]}
          </option>
        ))}
      </select>
      {edicao?.estado === "identificada" && <Valor nome={nome} edicao={edicao} aoMudar={aoMudar} />}
    </fieldset>
  );
}

function Valor({ nome, edicao, aoMudar }: PropsDaLinha & { edicao: Edicao }) {
  if (nome === "area") return <ValorDaArea edicao={edicao} aoMudar={aoMudar} />;
  if (nome === "direcao")
    return (
      <label className="flex items-center gap-1">
        <input
          type="checkbox"
          checked={edicao.direcao}
          onChange={(e) => aoMudar({ ...edicao, direcao: e.target.checked })}
        />
        Só a direção vê
      </label>
    );
  const escolher = (valor: string, nomeDoValor: string) =>
    aoMudar({ ...edicao, valor, nome: nomeDoValor });
  return nome === "espaco" ? (
    <SeletorDeEspaco valor={edicao.valor} aoEscolher={escolher} />
  ) : (
    <SeletorDeCliente valor={edicao.valor} nome={edicao.nome} aoEscolher={escolher} />
  );
}

function ValorDaArea({ edicao, aoMudar }: { edicao: Edicao; aoMudar: (e: Edicao) => void }) {
  const trocar = (a: Area, marcar: boolean) =>
    aoMudar({
      ...edicao,
      areas: marcar ? [...edicao.areas, a] : edicao.areas.filter((x) => x !== a),
    });
  return (
    <span className="flex flex-wrap gap-2">
      {AREAS.map((a) => (
        <label key={a} className="flex items-center gap-1">
          <input
            type="checkbox"
            checked={edicao.areas.includes(a)}
            onChange={(e) => trocar(a, e.target.checked)}
          />
          {NOMES_DAS_AREAS[a]}
        </label>
      ))}
    </span>
  );
}
