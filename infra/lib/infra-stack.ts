import * as cdk from "aws-cdk-lib/core";
import { Construct } from "constructs";
import * as lambda from "aws-cdk-lib/aws-lambda";
import path from "path";

export class InfraStack extends cdk.Stack {
  constructor(scope: Construct, id: string, props?: cdk.StackProps) {
    super(scope, id, props);

    new lambda.WebFunction(this, "WebFunction", {
      code: lambda.WebFunctionCode.fromAssetToManagedBucket(path.join(__dirname, "../../entry")),
      runtime: lambda.WebFunctionRuntime.NODEJS_24_X,
      defaultEndpointAuth: lambda.WebFunctionAuthType.APPLICATION_MANAGED,
    });

    new lambda.WebFunction(this, "ApacheWebFunction", {
      code: lambda.WebFunctionCode.fromAssetToManagedBucket(path.join(__dirname, "../../apache")),
      runtime: lambda.WebFunctionRuntime.NODEJS_24_X,
      defaultEndpointAuth: lambda.WebFunctionAuthType.APPLICATION_MANAGED,
    });

    const eventFn = new lambda.Function(this, "EventFunction", {
      runtime: lambda.Runtime.PROVIDED_AL2023,
      architecture: lambda.Architecture.ARM_64,
      handler: "bootstrap",
      code: lambda.Code.fromAsset(path.join(__dirname, "../../event")),
    });
    eventFn.addFunctionUrl({ authType: lambda.FunctionUrlAuthType.NONE });
  }
}
