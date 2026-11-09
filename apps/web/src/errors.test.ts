import { ApiStatusError, EncryptionError } from "@crewstead/api-client";
import { describe, expect, it } from "vitest";
import { EncryptionUnavailableError } from "./e2ee/content";
import { describeError } from "./errors";

describe("describeError", () => {
  it.each([
    [
      new EncryptionUnavailableError(),
      "Este conteúdo é cifrado. Libere a criptografia deste navegador para escrever.",
    ],
    [
      new EncryptionError(409, "rotation_required"),
      "A chave está sendo renovada. Tente de novo em instantes.",
    ],
    [
      new EncryptionError(409, "stale_generation"),
      "A chave mudou. Recarregamos; tente de novo.",
    ],
    [
      new EncryptionError(400, "encryption_required"),
      "Este conteúdo exige criptografia. Libere este navegador.",
    ],
    [
      new ApiStatusError(409, "secret operation"),
      "Outra alteração chegou primeiro ou o estado mudou. Recarregamos os dados.",
    ],
    [
      new ApiStatusError(403, "secret operation"),
      "Seu perfil não permite isso.",
    ],
    [
      new ApiStatusError(404, "secret operation"),
      "Não encontrado ou sem acesso.",
    ],
    [
      new ApiStatusError(429, "secret operation"),
      "Muitas tentativas. Aguarde um instante.",
    ],
    [new Error("private server details"), "Não foi possível concluir a ação."],
  ])("returns a safe explanation for %s", (error, message) => {
    expect(describeError(error)).toBe(message);
  });
});
