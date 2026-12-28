import { useState } from "react";

import { Button } from "@/ui/button";

import { useConexaoClickUp } from "../../api/conexao-clickup";
import { estaAtiva, useImportacoes } from "../../api/importacoes";
import { CabecalhoDoCadastro } from "../cadastros/partes-do-cadastro";
import { Acompanhamento } from "./acompanhamento";
import { Anteriores } from "./anteriores";
import { Conexao } from "./conexao";
import { NovaImportacao } from "./nova-importacao";

interface Props {
  aoFechar: () => void;
  aoAbrirTarefa: (id: string) => void;
}

// sem escolha, abre a que está rodando ou à espera de confirmação; se não há, o formulário de uma nova
type Vista = { tipo: "nova" } | { tipo: "ver"; id: string };

export function ImportarDoClickUp({ aoFechar, aoAbrirTarefa }: Props) {
  const importacoes = useImportacoes();
  const [escolhida, setEscolhida] = useState<Vista>();
  const ativa = importacoes.data?.find(estaAtiva);
  const deAgora = ativa ?? importacoes.data?.find((i) => i.estado === "aguardando");
  const ver = (id: string) => setEscolhida({ tipo: "ver", id });
  // fica nela depois que termina, para o relatório não sumir da tela
  if (escolhida === undefined && deAgora !== undefined) ver(deAgora.id);
  const verAtiva = async () => {
    const achada = (await importacoes.refetch()).data?.find(estaAtiva);
    if (achada !== undefined) ver(achada.id);
  };
  const id = escolhida?.tipo === "ver" ? escolhida.id : undefined;
  return (
    <section aria-label="Importar do ClickUp" className="flex max-w-2xl flex-col gap-6">
      <CabecalhoDoCadastro titulo="Importar do ClickUp" aoFechar={aoFechar} />
      <Conexao />
      {id !== undefined && <Acompanhamento key={id} id={id} aoAbrirTarefa={aoAbrirTarefa} />}
      {id !== undefined && ativa === undefined && (
        <Button
          variante="contorno"
          className="self-start"
          onClick={() => setEscolhida({ tipo: "nova" })}
        >
          Nova importação
        </Button>
      )}
      {/* enquanto a lista carrega, ainda não se sabe se há uma rodando */}
      {id === undefined && !importacoes.isPending && (
        <Nova aoCriar={ver} aoVerAtiva={() => void verAtiva()} />
      )}
      <Anteriores consulta={importacoes} aberta={id} aoAbrir={ver} />
    </section>
  );
}

// sem token cadastrado não há o que listar: o topo da tela já diz o que fazer
function Nova(p: { aoCriar: (id: string) => void; aoVerAtiva: () => void }) {
  const conexao = useConexaoClickUp().data;
  if (conexao?.cadastrada !== true) return null;
  const versao = conexao.cadastradaEm ?? "";
  return <NovaImportacao key={versao} versao={versao} {...p} />;
}
