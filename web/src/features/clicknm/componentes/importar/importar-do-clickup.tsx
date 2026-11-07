import { useState } from "react";

import { Button } from "@/ui/button";

import { estaAtiva, useImportacoes } from "../../api/importacoes";
import { CabecalhoDoCadastro } from "../cadastros/partes-do-cadastro";
import { Acompanhamento } from "./acompanhamento";
import { Anteriores } from "./anteriores";
import { NovaImportacao } from "./nova-importacao";

// sem escolha, abre a que está rodando; se não há, o formulário de uma nova
type Vista = { tipo: "nova" } | { tipo: "ver"; id: string };

export function ImportarDoClickUp({ aoFechar }: { aoFechar: () => void }) {
  const importacoes = useImportacoes();
  const [escolhida, setEscolhida] = useState<Vista>();
  const ativa = importacoes.data?.find(estaAtiva);
  const vista =
    escolhida ?? (ativa === undefined ? { tipo: "nova" } : { tipo: "ver", id: ativa.id });
  const ver = (id: string) => setEscolhida({ tipo: "ver", id });
  const verAtiva = async () => {
    const achada = (await importacoes.refetch()).data?.find(estaAtiva);
    if (achada !== undefined) ver(achada.id);
  };
  return (
    <section aria-label="Importar do ClickUp" className="flex max-w-2xl flex-col gap-6">
      <CabecalhoDoCadastro titulo="Importar do ClickUp" aoFechar={aoFechar} />
      {/* enquanto a lista carrega, ainda não se sabe se há uma rodando */}
      {escolhida === undefined && importacoes.isPending ? null : vista.tipo === "nova" ? (
        <NovaImportacao aoCriar={ver} aoVerAtiva={() => void verAtiva()} />
      ) : (
        <>
          <Acompanhamento key={vista.id} id={vista.id} />
          {ativa === undefined && (
            <Button
              variante="contorno"
              className="h-8 self-start"
              onClick={() => setEscolhida({ tipo: "nova" })}
            >
              Nova importação
            </Button>
          )}
        </>
      )}
      <Anteriores
        consulta={importacoes}
        aberta={vista.tipo === "ver" ? vista.id : undefined}
        aoAbrir={ver}
      />
    </section>
  );
}
