import "dotenv/config";

import express from "express";
import { AtlasExpressClient } from "@runonatlas/express";

const app = express();
const port = process.env.PORT || 9875;

const atlasExpress = new AtlasExpressClient(
  (req) => (req.headers["x-customer-id"] as string) ?? ""
);

app.use(express.json());
app.use("/", atlasExpress.router);

app.listen(port, () => {
  console.log(`Server is running on port ${port}`);
});
