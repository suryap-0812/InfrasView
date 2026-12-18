from typing import Any, Literal, Optional
from pydantic import BaseModel, Field


SupportedType = Literal[
    "aws_vpc",
    "aws_subnet",
    "aws_security_group",
    "aws_instance",
    "aws_s3_bucket",
    "aws_db_instance",
]


class SpecNodeUI(BaseModel):
    x: float = 0
    y: float = 0


class SpecNode(BaseModel):
    id: str = Field(..., pattern=r"^[a-zA-Z][a-zA-Z0-9_]*$")
    type: SupportedType
    label: str
    config: dict[str, Any] = Field(default_factory=dict)
    ui: Optional[SpecNodeUI] = None


class SpecEdge(BaseModel):
    from_node: str = Field(..., alias="from")
    to: str
    type: str = "DEPLOYED_IN"

    model_config = {"populate_by_name": True}


class InfraSpec(BaseModel):
    spec_version: str = "1.0"
    name: str = "ai-generated-stack"
    account_id: str = "000000000000"
    region: str = "us-east-1"
    nodes: list[SpecNode]
    edges: list[SpecEdge] = Field(default_factory=list)


class Finding(BaseModel):
    severity: Literal["critical", "high", "medium", "low", "info"]
    title: str
    resource_id: Optional[str] = None
    recommendation: str


class ChatRequest(BaseModel):
    account_id: Optional[str] = Field(default="", max_length=64, pattern=r"^[a-zA-Z0-9_-]*$")
    region: Optional[str] = Field(default="", max_length=32, pattern=r"^[a-z0-9-]*$")
    message: str = Field(..., min_length=1, max_length=4000)
    llm_mode: Optional[Literal["auto", "ollama", "api_key"]] = "auto"
    llm_provider: Optional[str] = Field(default="", max_length=32, pattern=r"^[a-z0-9_-]*$")
    llm_model: Optional[str] = Field(default="", max_length=128)
    llm_api_key: Optional[str] = Field(default="", max_length=512, repr=False)
    ollama_base_url: Optional[str] = Field(default="", max_length=256, pattern=r"^(https?://[a-zA-Z0-9._:-]+)?$")


class ChatResponse(BaseModel):
    agent: str
    intent: str
    reply: str
    findings: list[Finding] = Field(default_factory=list)
    draft_spec: Optional[InfraSpec] = None
    used_llm: bool = False
