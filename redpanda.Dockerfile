FROM redpandadata/redpanda:v23.2.26 as redpanda
RUN rpk config set redpanda.auto_create_topics_enabled true
