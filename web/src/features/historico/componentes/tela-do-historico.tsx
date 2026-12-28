import { useState, type ReactNode } from "react";

import { Button } from "@/ui/button";

import { CarregarFotografia } from "./carregar-fotografia";
import { ChaveDoCaco } from "./chave-do-caco";
import { ListaDeFotografias } from "./lista-de-fotografias";
import { PermissoesDosRegistros } from "./permissoes-dos-registros";
import { ReconciliacaoDaFotografia } from "./reconciliacao-da-fotografia";
import { RelatorioDaFotografia } from "./relatorio-da-fotografia";
import { RevisaoDosSanitizados } from "./revisao-dos-sanitizados";

type Aba = "relatorio" | "permissoes" | "revisao" | "reconciliacao";

const ABAS: { aba: Aba; rotulo: string }[] = [
  { aba: "relatorio", rotulo: "Relatório" },
  { aba: "permissoes", rotulo: "Permissões" },
  { aba: "revisao", rotulo: "Revisão dos sanitizados" },
  { aba: "reconciliacao", rotulo: "Reconciliação" },
];

// spec 094: só admin; fica em Conexões > Google Drive > acervo
export function TelaDoHistorico() {
  const [aberta, setAberta] = useState<string>();
  const [carregando, setCarregando] = useState(false);
  const abrir = (id: string) => setAberta(id);
  return (
    <div className="space-y-5">
      <ChaveDoCaco />
      <Bloco titulo="Fotografias">
        <Button variante="contorno" className="h-8" onClick={() => setCarregando((v) => !v)}>
          {carregando ? "Fechar a carga" : "Carregar fotografia"}
        </Button>
        {carregando && <CarregarFotografia aoCarregar={abrir} />}
        <ListaDeFotografias aberta={aberta} aoAbrir={abrir} />
      </Bloco>
      {aberta !== undefined && <FotografiaAberta key={aberta} id={aberta} />}
    </div>
  );
}

function Bloco({ titulo, children }: { titulo: string; children: ReactNode }) {
  return (
    <section className="space-y-3">
      <h3 className="text-sm font-semibold">{titulo}</h3>
      {children}
    </section>
  );
}

function FotografiaAberta({ id }: { id: string }) {
  const [aba, setAba] = useState<Aba>("relatorio");
  return (
    <Bloco titulo="Fotografia aberta">
      <div role="tablist" className="flex gap-4 border-b text-sm">
        {ABAS.map((a) => (
          <button
            key={a.aba}
            type="button"
            role="tab"
            aria-selected={aba === a.aba}
            onClick={() => setAba(a.aba)}
            className={
              aba === a.aba
                ? "-mb-px border-b-2 border-[#0045d5] pb-1.5 font-medium"
                : "pb-1.5 text-muted-foreground"
            }
          >
            {a.rotulo}
          </button>
        ))}
      </div>
      {aba === "relatorio" && <RelatorioDaFotografia id={id} />}
      {aba === "permissoes" && <PermissoesDosRegistros id={id} />}
      {aba === "revisao" && <RevisaoDosSanitizados id={id} />}
      {aba === "reconciliacao" && <ReconciliacaoDaFotografia id={id} />}
    </Bloco>
  );
}
