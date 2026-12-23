import { useState } from "react";

import { ehStatus } from "@/api/erro";
import { Button } from "@/ui/button";
import { Input } from "@/ui/input";

import {
  useArquivosDoDrive,
  useDesconectarDrive,
  useDrive,
  useImportarDoDrive,
} from "../api/drive";
import { detalheDoErro } from "../api/problema";

function avisoDoErro(erro: unknown): string {
  if (ehStatus(erro, 409))
    return "A conexão com o Google Drive caiu. Conecte de novo.";
  if (ehStatus(erro, 422))
    return detalheDoErro(erro) ?? "Este arquivo não pode ser importado.";
  if (ehStatus(erro, 503))
    return "O Google Drive não está configurado neste servidor.";
  return "O Google Drive não respondeu. Tente de novo em instantes.";
}

// volta do consentimento do Google: /minutonm?drive=ok|erro
export function retornoDoDrive(): "ok" | "erro" | null {
  const v = new URLSearchParams(window.location.search).get("drive");
  return v === "ok" || v === "erro" ? v : null;
}

const TIPOS: Record<string, string> = {
  "application/vnd.google-apps.document": "Google Docs",
  "application/pdf": "PDF",
  "text/plain": "Texto",
};

export function DoGoogleDrive({
  contatoId,
  aoTerminar,
}: {
  contatoId: string;
  aoTerminar: () => void;
}) {
  const drive = useDrive();
  const desconectar = useDesconectarDrive();
  const [busca, setBusca] = useState("");
  const conectado = drive.data?.conectado === true;
  const arquivos = useArquivosDoDrive(busca.trim(), conectado);
  const importar = useImportarDoDrive(contatoId);
  const retorno = retornoDoDrive();

  if (drive.isPending)
    return <p className="text-sm text-muted-foreground">Carregando…</p>;
  if (drive.isError || drive.data.configurado !== true) {
    return (
      <p role="alert" className="text-sm text-muted-foreground">
        O Google Drive não está configurado neste servidor. Peça ao
        administrador.
      </p>
    );
  }
  return (
    <div className="space-y-2 rounded-md border p-3">
      {retorno === "erro" && (
        <p role="alert" className="text-sm text-destructive">
          Não foi possível conectar o Google Drive. Tente de novo.
        </p>
      )}
      {!conectado ? (
        <div className="flex items-center justify-between gap-2">
          <p className="text-sm">
            Conecte o seu Google Drive para importar documentos.
          </p>
          <a
            href="/v1/minutas/drive/conectar"
            className="inline-flex h-8 items-center rounded-md border px-3 text-sm font-medium hover:bg-muted"
          >
            Conectar Google Drive
          </a>
        </div>
      ) : (
        <>
          <div className="flex items-center gap-2">
            <Input
              aria-label="Buscar no Drive"
              placeholder="Buscar pelo nome"
              maxLength={200}
              value={busca}
              onChange={(e) => setBusca(e.target.value)}
            />
            <Button
              variante="fantasma"
              disabled={desconectar.isPending}
              onClick={() => desconectar.mutate()}
            >
              Desconectar
            </Button>
          </div>
          {arquivos.isError && (
            <p role="alert" className="text-sm text-destructive">
              {avisoDoErro(arquivos.error)}
            </p>
          )}
          {arquivos.data?.itens.length === 0 && (
            <p className="text-sm text-muted-foreground">
              Nenhum Google Docs, PDF ou texto encontrado.
            </p>
          )}
          <ul className="max-h-64 divide-y overflow-y-auto">
            {arquivos.data?.itens.map((a) => (
              <li
                key={a.id}
                className="flex items-center justify-between gap-2 py-1.5 text-sm"
              >
                <span className="truncate">
                  {a.nome}{" "}
                  <span className="text-xs text-muted-foreground">
                    {TIPOS[a.mime] ?? a.mime}
                  </span>
                </span>
                <Button
                  variante="contorno"
                  className="h-7"
                  disabled={importar.isPending}
                  onClick={() =>
                    importar.mutate(a.id, { onSuccess: aoTerminar })
                  }
                >
                  Importar
                </Button>
              </li>
            ))}
          </ul>
          {importar.isError && (
            <p role="alert" className="text-sm text-destructive">
              {avisoDoErro(importar.error)}
            </p>
          )}
        </>
      )}
    </div>
  );
}
