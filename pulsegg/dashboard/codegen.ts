import type { CodegenConfig } from "@graphql-codegen/cli";

const config: CodegenConfig = {
  schema: "http://localhost:8080/graphql",
  documents: ["app/**/*.tsx", "components/**/*.tsx"],
  generates: {
    "./generated/": {
      preset: "client",
      config: {
        strictScalars: true,
        scalars: {
          Time: "string",
          ID: "string",
        },
      },
    },
  },
};

export default config;
