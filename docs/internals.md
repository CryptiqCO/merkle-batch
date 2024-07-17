# Merkle internals

Leaves are prefixed with `0x00`; internal nodes prepend `0x01` prior to hashing with SHA256. Duplicated final nodes during odd layering repeat the lone hash to mimic classic binary trees without inventing sentinel values.
