import os
from pydantic import BaseModel, Field
from pydantic_settings import BaseSettings, SettingsConfigDict


class ClusterConfig(BaseModel):
    cluster_id: str
    url: str
    bearer_token: str | None = None


class Settings(BaseSettings):
    model_config = SettingsConfigDict(env_file=".env", env_prefix="HELIOS_", extra="ignore")

    aws_region: str = "us-east-1"
    bedrock_model_id: str = "us.anthropic.claude-3-7-sonnet-20250219-v1:0"
    bedrock_api_key: str | None = None  # Maps to AWS_BEARER_TOKEN_BEDROCK when set
    max_tool_steps: int = 8
    host: str = "0.0.0.0"
    port: int = 8000
    clusters: list[ClusterConfig] = Field(default_factory=list)


settings = Settings()

if settings.bedrock_api_key:
    os.environ["AWS_BEARER_TOKEN_BEDROCK"] = settings.bedrock_api_key