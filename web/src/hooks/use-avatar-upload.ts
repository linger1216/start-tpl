import { useCallback, useState } from "react";

import { useFileUpload } from "#/hooks/use-file-upload";

/** 头像上传：公共桶 + 缩略图地址；个人资料与用户管理共用。 */
export function useAvatarUpload() {
	const { upload } = useFileUpload();
	const [uploading, setUploading] = useState(false);
	const [percent, setPercent] = useState(0);

	const uploadAvatar = useCallback(
		async (file: File): Promise<string> => {
			setUploading(true);
			setPercent(0);
			try {
				const result = await upload(file, "public", setPercent);
				if (!result.ok) throw new Error(result.message);
				const url = result.row.thumbUrl;
				if (!url) throw new Error("上传成功，但没有拿到可访问地址");
				return url;
			} finally {
				setUploading(false);
			}
		},
		[upload],
	);

	return { uploading, percent, uploadAvatar };
}
